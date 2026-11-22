// Package seed carga el contenido inicial de una escuela (volcado del perfil
// estático del sitio) sin pisar nada que ya se haya editado desde el panel.
package seed

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"portal-unt-back/internal/content"
	"portal-unt-back/internal/docentes"
	"portal-unt-back/internal/media"
	"portal-unt-back/internal/plan"
	"portal-unt-back/internal/tenant"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Deps struct {
	DB       *pgxpool.Pool
	Content  *content.Service
	Media    *media.Store
	Docentes *docentes.Store
	Plan     *plan.Store
}

type archivo struct {
	Universidad struct{ Slug, Nombre, Siglas string }  `json:"universidad"`
	Facultad    struct{ Slug, Nombre string }          `json:"facultad"`
	Escuela     struct{ Slug, Nombre, Dominio string } `json:"escuela"`
	Contenido   map[string]map[string]json.RawMessage  `json:"contenido"`
	Docentes    []docentes.Docente                     `json:"docentes"`
	Plan        *struct {
		Anio    int                `json:"anio"`
		Version string             `json:"version"`
		Nombre  string             `json:"nombre"`
		PDF     *string            `json:"pdf"`
		Cursos  []plan.ImportCurso `json:"cursos"`
	} `json:"plan"`
}

// Run es idempotente: si la sección "site" de la escuela ya existe, no hace nada.
func Run(ctx context.Context, d Deps, ruta string) error {
	raw, err := os.ReadFile(ruta) // #nosec G304 -- ruta de la configuración del operador (SEED_FILE), no de una petición
	if err != nil {
		return fmt.Errorf("leer seed: %w", err)
	}
	var a archivo
	if err := json.Unmarshal(raw, &a); err != nil {
		return fmt.Errorf("seed inválido: %w", err)
	}
	assets := filepath.Join(filepath.Dir(ruta), "assets")

	var uid, fid, eid int64
	if err := d.DB.QueryRow(ctx, `INSERT INTO universidad (slug, nombre, siglas) VALUES ($1,$2,$3)
		ON CONFLICT (slug) DO UPDATE SET slug=EXCLUDED.slug RETURNING id`, a.Universidad.Slug, a.Universidad.Nombre, a.Universidad.Siglas).Scan(&uid); err != nil {
		return err
	}
	if err := d.DB.QueryRow(ctx, `INSERT INTO facultad (universidad_id, slug, nombre) VALUES ($1,$2,$3)
		ON CONFLICT (universidad_id, slug) DO UPDATE SET slug=EXCLUDED.slug RETURNING id`, uid, a.Facultad.Slug, a.Facultad.Nombre).Scan(&fid); err != nil {
		return err
	}
	if err := d.DB.QueryRow(ctx, `INSERT INTO escuela (facultad_id, slug, nombre, dominio) VALUES ($1,$2,$3,$4)
		ON CONFLICT (slug) DO UPDATE SET slug=EXCLUDED.slug RETURNING id`, fid, a.Escuela.Slug, a.Escuela.Nombre, a.Escuela.Dominio).Scan(&eid); err != nil {
		return err
	}
	var sembrada bool
	if err := d.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM contenido WHERE ambito_tipo='escuela' AND ambito_id=$1 AND clave='site')`, eid).Scan(&sembrada); err != nil {
		return err
	}
	if sembrada {
		log.Printf("seed: la escuela %q ya está cargada, se omite", a.Escuela.Slug)
		return nil
	}

	ambitos := map[string]tenant.Ambito{
		tenant.Universidad: {Tipo: tenant.Universidad, ID: uid},
		tenant.Facultad:    {Tipo: tenant.Facultad, ID: fid},
		tenant.Escuela:     {Tipo: tenant.Escuela, ID: eid},
	}
	escuelaAmb := ambitos[tenant.Escuela]
	ing := &ingestor{media: d.Media, assets: assets, vistos: map[string]string{}}

	// Entidades primero; "site" al final porque actúa como marca de seed completo.
	for i := range a.Docentes {
		doc := &a.Docentes[i]
		doc.EscuelaID, doc.Orden, doc.Publicado = eid, i, true
		if doc.FotoURL != nil {
			if u, err := ing.url(ctx, escuelaAmb, *doc.FotoURL); err == nil {
				doc.FotoURL = &u
			} else {
				doc.FotoURL = nil
			}
		}
		if err := doc.Normalizar(); err != nil {
			return fmt.Errorf("docente %q: %w", doc.Nombre, err)
		}
		if err := d.Docentes.Create(ctx, doc); err != nil {
			return fmt.Errorf("docente %q: %w", doc.Nombre, err)
		}
	}
	if a.Plan != nil {
		p := plan.Plan{EscuelaID: eid, Anio: a.Plan.Anio, Version: a.Plan.Version, Nombre: a.Plan.Nombre}
		if a.Plan.PDF != nil {
			if u, err := ing.url(ctx, escuelaAmb, *a.Plan.PDF); err == nil {
				p.PdfURL = &u
			}
		}
		if err := d.Plan.CreatePlan(ctx, &p); err != nil {
			return fmt.Errorf("plan: %w", err)
		}
		if err := d.Plan.Importar(ctx, p.ID, a.Plan.Cursos); err != nil {
			return fmt.Errorf("plan: %w", err)
		}
		if err := d.Plan.SetVigente(ctx, p.ID); err != nil {
			return err
		}
	}
	for _, nivel := range []string{tenant.Universidad, tenant.Facultad, tenant.Escuela} {
		for clave, datos := range a.Contenido[nivel] {
			if nivel == tenant.Escuela && clave == "site" {
				continue
			}
			if err := guardar(ctx, d, ing, ambitos[nivel], clave, datos); err != nil {
				return err
			}
		}
	}
	if datos, ok := a.Contenido[tenant.Escuela]["site"]; ok {
		if err := guardar(ctx, d, ing, escuelaAmb, "site", datos); err != nil {
			return err
		}
	}
	log.Printf("seed: escuela %q cargada (%d docentes, %d cursos)", a.Escuela.Slug, len(a.Docentes), cursos(a))
	return nil
}

func cursos(a archivo) int {
	if a.Plan == nil {
		return 0
	}
	return len(a.Plan.Cursos)
}

func guardar(ctx context.Context, d Deps, ing *ingestor, amb tenant.Ambito, clave string, datos json.RawMessage) error {
	var v any
	if err := json.Unmarshal(datos, &v); err != nil {
		return fmt.Errorf("%s/%s: %w", amb.Tipo, clave, err)
	}
	v, err := ing.reemplazar(ctx, amb, v)
	if err != nil {
		return err
	}
	out, _ := json.Marshal(v)
	if _, err := d.Content.Put(ctx, amb, clave, out, nil, -1); err != nil {
		return fmt.Errorf("%s/%s: %w", amb.Tipo, clave, err)
	}
	return nil
}

// ingestor sube a la biblioteca los archivos referenciados como "asset:ruta".
type ingestor struct {
	media  *media.Store
	assets string
	vistos map[string]string
}

func (g *ingestor) url(ctx context.Context, amb tenant.Ambito, valor string) (string, error) {
	if !strings.HasPrefix(valor, "asset:") {
		return valor, nil
	}
	rel := strings.TrimPrefix(valor, "asset:")
	clave := amb.Tipo + "|" + rel
	if u, ok := g.vistos[clave]; ok {
		return u, nil
	}
	datos, err := os.ReadFile(filepath.Join(g.assets, filepath.FromSlash(rel)))
	if err != nil {
		log.Printf("seed: archivo no encontrado %q (se deja vacío)", rel)
		return "", err
	}
	tipo := media.TipoImagen
	if strings.EqualFold(filepath.Ext(rel), ".pdf") {
		tipo = media.TipoDocumento
	}
	m, err := g.media.Guardar(ctx, amb, filepath.Base(rel), tipo, datos, nil)
	if err != nil {
		return "", fmt.Errorf("asset %s: %w", rel, err)
	}
	g.vistos[clave] = m.URL
	return m.URL, nil
}

func (g *ingestor) reemplazar(ctx context.Context, amb tenant.Ambito, v any) (any, error) {
	switch t := v.(type) {
	case string:
		if strings.HasPrefix(t, "asset:") {
			u, err := g.url(ctx, amb, t)
			if err != nil {
				return "", nil // archivo ausente: queda vacío para completarlo desde el panel
			}
			return u, nil
		}
	case []any:
		for i := range t {
			r, err := g.reemplazar(ctx, amb, t[i])
			if err != nil {
				return nil, err
			}
			t[i] = r
		}
	case map[string]any:
		for k := range t {
			r, err := g.reemplazar(ctx, amb, t[k])
			if err != nil {
				return nil, err
			}
			t[k] = r
		}
	}
	return v, nil
}
