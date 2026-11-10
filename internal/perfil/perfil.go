package perfil

import (
	"bytes"
	"compress/gzip"
	"time"

	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"golang.org/x/sync/singleflight"
	"sync"

	"portal-unt-back/internal/content"
	"portal-unt-back/internal/docentes"
	"portal-unt-back/internal/noticias"
	"portal-unt-back/internal/plan"
	"portal-unt-back/internal/tenant"

	"golang.org/x/sync/errgroup"
)

// Paquete es el perfil público ya serializado, listo para servir con ETag.
type Paquete struct {
	Cuerpo []byte
	Gzip   []byte // el mismo cuerpo ya comprimido: se comprime una vez al armarlo, no en cada visita
	ETag   string
}

// Builder arma el perfil completo de una escuela: contenido fusionado
// (universidad → facultad → escuela) más docentes, noticias y malla.
type Builder struct {
	Tenant   *tenant.Store
	Content  *content.Service
	Docentes *docentes.Store
	Noticias *noticias.Store
	Plan     *plan.Store

	mu    sync.RWMutex
	cache map[string]*Paquete
	gen   uint64 // sube con cada invalidación: impide guardar en caché un paquete armado con datos viejos
	sf    singleflight.Group
}

// Invalidar descarta la caché; se llama tras cualquier cambio de contenido.
func (b *Builder) Invalidar() {
	b.mu.Lock()
	b.cache = nil
	b.gen++
	b.mu.Unlock()
}

func (b *Builder) Obtener(ctx context.Context, slug string) (*Paquete, error) {
	b.mu.RLock()
	if p, ok := b.cache[slug]; ok {
		b.mu.RUnlock()
		return p, nil
	}
	b.mu.RUnlock()
	// Una sola construcción a la vez por escuela, y que no dependa de que el navegador que la pidió
	// siga esperando (si cancelaba, todos los demás recibían un error 500).
	v, err, _ := b.sf.Do(slug, func() (any, error) {
		b.mu.RLock()
		g := b.gen
		b.mu.RUnlock()
		cctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), 45*time.Second)
		defer cancelar()
		p, err := b.construir(cctx, slug)
		if err != nil {
			return nil, err
		}
		b.mu.Lock()
		if b.gen == g { // si hubo un cambio mientras se armaba, este paquete ya está viejo: no se guarda
			if b.cache == nil {
				b.cache = map[string]*Paquete{}
			}
			b.cache[slug] = p
		}
		b.mu.Unlock()
		return p, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(*Paquete), nil
}

func (b *Builder) construir(ctx context.Context, slug string) (*Paquete, error) {
	esc, err := b.Tenant.EscuelaBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	cadena := []tenant.Ambito{{Tipo: tenant.Universidad, ID: esc.UniversidadID}, {Tipo: tenant.Facultad, ID: esc.FacultadID}, {Tipo: tenant.Escuela, ID: esc.ID}}

	var (
		out   map[string]any
		docs  []docentes.Docente
		ns    []noticias.Noticia
		malla map[string]any
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (e error) { out, e = b.Content.Fusionado(gctx, cadena); return })
	g.Go(func() (e error) { docs, e = b.Docentes.List(gctx, esc.ID, true); return })
	g.Go(func() (e error) { ns, _, e = b.Noticias.List(gctx, esc.ID, true, 12, 0); return })
	g.Go(func() (e error) { malla, e = b.Plan.Malla(gctx, esc.ID); return })
	if err := g.Wait(); err != nil {
		return nil, err
	}

	out["escuela"] = esc
	out["docentes"] = docentes.Publico(docs)
	pub := make([]map[string]any, 0, len(ns))
	for _, n := range ns {
		pub = append(pub, n.Publico())
	}
	out["noticias"] = pub
	out["malla"] = malla
	cuerpo, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	h := sha256.Sum256(cuerpo)
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if _, err := zw.Write(cuerpo); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return &Paquete{Cuerpo: cuerpo, Gzip: buf.Bytes(), ETag: `"` + hex.EncodeToString(h[:8]) + `"`}, nil
}
