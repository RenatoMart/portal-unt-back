package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"portal-unt-back/internal/tenant"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "golang.org/x/image/webp"
)

const MaxBytes = 10 << 20 // 10 MB

var ErrTipo = errors.New("tipo de archivo no permitido (use JPG, PNG, WebP, GIF, SVG o PDF)")
var ErrTamano = errors.New("el archivo supera los 10 MB")

type Media struct {
	ID             int64     `json:"id"`
	AmbitoTipo     string    `json:"ambitoTipo"`
	AmbitoID       int64     `json:"ambitoId"`
	NombreOriginal string    `json:"nombreOriginal"`
	Mime           string    `json:"mime"`
	Tamano         int64     `json:"tamano"`
	Ancho          *int      `json:"ancho"`
	Alto           *int      `json:"alto"`
	URL            string    `json:"url"`
	CreadoEn       time.Time `json:"creadoEn"`
}

type Store struct {
	DB  *pgxpool.Pool
	Dir string
}

func URL(id int64, ext string) string { return fmt.Sprintf("/media/%d%s", id, ext) }

// detectar valida el tipo real por contenido (no por la extensión declarada).
func detectar(datos []byte, nombre string) (mime, ext string, err error) {
	muestra := datos
	if len(muestra) > 512 {
		muestra = muestra[:512]
	}
	switch t := http.DetectContentType(muestra); {
	case t == "image/jpeg":
		return t, ".jpg", nil
	case t == "image/png":
		return t, ".png", nil
	case t == "image/webp":
		return t, ".webp", nil
	case t == "image/gif":
		return t, ".gif", nil
	case t == "application/pdf":
		return t, ".pdf", nil
	}
	if strings.EqualFold(filepath.Ext(nombre), ".svg") {
		inicio := strings.ToLower(string(datos[:min(len(datos), 2048)]))
		if strings.Contains(inicio, "<svg") {
			return "image/svg+xml", ".svg", nil
		}
	}
	return "", "", ErrTipo
}

// Guardar valida y almacena un archivo en disco y registra su metadato.
func (s *Store) Guardar(ctx context.Context, a tenant.Ambito, nombre string, datos []byte, autor *int64) (*Media, error) {
	if len(datos) > MaxBytes {
		return nil, ErrTamano
	}
	if len(datos) == 0 {
		return nil, errors.New("archivo vacío")
	}
	mime, ext, err := detectar(datos, nombre)
	if err != nil {
		return nil, err
	}
	m := Media{AmbitoTipo: a.Tipo, AmbitoID: a.ID, NombreOriginal: filepath.Base(nombre), Mime: mime, Tamano: int64(len(datos))}
	if strings.HasPrefix(mime, "image/") && mime != "image/svg+xml" {
		if cfg, _, err := image.DecodeConfig(bytes.NewReader(datos)); err == nil {
			m.Ancho, m.Alto = &cfg.Width, &cfg.Height
		}
	}
	if err := s.DB.QueryRow(ctx, `INSERT INTO media (ambito_tipo, ambito_id, nombre_original, mime, extension, tamano, ancho, alto, subido_por)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id, creado_en`,
		m.AmbitoTipo, m.AmbitoID, m.NombreOriginal, m.Mime, ext, m.Tamano, m.Ancho, m.Alto, autor).Scan(&m.ID, &m.CreadoEn); err != nil {
		return nil, err
	}
	m.URL = URL(m.ID, ext)
	if err := os.MkdirAll(s.Dir, 0o750); err == nil {
		tmp := filepath.Join(s.Dir, fmt.Sprintf(".%d.tmp", m.ID))
		if err = os.WriteFile(tmp, datos, 0o600); err == nil {
			err = os.Rename(tmp, filepath.Join(s.Dir, fmt.Sprintf("%d%s", m.ID, ext)))
		}
		if err != nil {
			_, _ = s.DB.Exec(ctx, `DELETE FROM media WHERE id=$1`, m.ID)
			return nil, err
		}
	} else {
		_, _ = s.DB.Exec(ctx, `DELETE FROM media WHERE id=$1`, m.ID)
		return nil, err
	}
	return &m, nil
}

func (s *Store) List(ctx context.Context, a tenant.Ambito) ([]Media, error) {
	rows, err := s.DB.Query(ctx, `SELECT id, ambito_tipo, ambito_id, nombre_original, mime, extension, tamano, ancho, alto, creado_en
		FROM media WHERE ambito_tipo=$1 AND ambito_id=$2 ORDER BY id DESC LIMIT 500`, a.Tipo, a.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Media{}
	for rows.Next() {
		var m Media
		var ext string
		if err := rows.Scan(&m.ID, &m.AmbitoTipo, &m.AmbitoID, &m.NombreOriginal, &m.Mime, &ext, &m.Tamano, &m.Ancho, &m.Alto, &m.CreadoEn); err != nil {
			return nil, err
		}
		m.URL = URL(m.ID, ext)
		out = append(out, m)
	}
	return out, rows.Err()
}

// Handler sirve los archivos subidos con cabeceras seguras.
func (s *Store) Handler() http.Handler {
	fs := http.StripPrefix("/media/", http.FileServer(http.Dir(s.Dir)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
		fs.ServeHTTP(w, r)
	})
}

// Get devuelve el metadato de un archivo (para comprobar permisos antes de borrarlo).
func (s *Store) Get(ctx context.Context, id int64) (*Media, string, error) {
	var m Media
	var ext string
	err := s.DB.QueryRow(ctx, `SELECT id, ambito_tipo, ambito_id, nombre_original, mime, extension, tamano, ancho, alto, creado_en
		FROM media WHERE id=$1`, id).Scan(&m.ID, &m.AmbitoTipo, &m.AmbitoID, &m.NombreOriginal, &m.Mime, &ext, &m.Tamano, &m.Ancho, &m.Alto, &m.CreadoEn)
	if err != nil {
		return nil, "", tenant.ErrNoEncontrado
	}
	m.URL = URL(m.ID, ext)
	return &m, ext, nil
}

// Eliminar borra el registro y el archivo del disco.
func (s *Store) Eliminar(ctx context.Context, id int64) error {
	_, ext, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if _, err := s.DB.Exec(ctx, `DELETE FROM media WHERE id=$1`, id); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(s.Dir, fmt.Sprintf("%d%s", id, ext))); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
