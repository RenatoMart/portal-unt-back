package media

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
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

var ErrTipo = errors.New("tipo de archivo no permitido para este campo (imagen: JPG, PNG, WebP, GIF o SVG; documento: PDF)")
var ErrPDFActivo = errors.New("el PDF contiene scripts o archivos incrustados y no se admite")
var ErrVacio = errors.New("el archivo está vacío")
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

// Tipos de subida: lo que el campo pide. Una imagen nunca puede ser un PDF y viceversa.
const (
	TipoImagen    = "imagen"
	TipoDocumento = "documento"
)

var ErrContenido = errors.New("el archivo está dañado o su contenido no coincide con su tipo")

// detectar valida el tipo real por contenido (no por la extensión declarada) y devuelve los bytes a guardar.
// Las imágenes se decodifican por completo y se vuelven a codificar (JPEG/PNG/GIF): así se descarta cualquier
// carga escondida tras una cabecera válida. WebP solo se decodifica (la biblioteca estándar no lo codifica).
func detectar(datos []byte, nombre, tipo string) (mime, ext string, salida []byte, err error) {
	muestra := datos
	if len(muestra) > 512 {
		muestra = muestra[:512]
	}
	t := http.DetectContentType(muestra)
	if tipo == TipoDocumento {
		if t != "application/pdf" {
			return "", "", nil, ErrTipo
		}
		if pdfActivo(datos) {
			return "", "", nil, ErrPDFActivo
		}
		return t, ".pdf", datos, nil
	}
	switch t {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
		img, formato, derr := image.Decode(bytes.NewReader(datos))
		if derr != nil {
			return "", "", nil, ErrContenido
		}
		var buf bytes.Buffer
		switch formato {
		case "jpeg":
			err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 92})
			mime, ext = "image/jpeg", ".jpg"
		case "png":
			err = png.Encode(&buf, img)
			mime, ext = "image/png", ".png"
		case "gif":
			g, gerr := gif.DecodeAll(bytes.NewReader(datos))
			if gerr != nil {
				return "", "", nil, ErrContenido
			}
			err = gif.EncodeAll(&buf, g)
			mime, ext = "image/gif", ".gif"
		case "webp":
			return "image/webp", ".webp", datos, nil
		default:
			return "", "", nil, ErrTipo
		}
		if err != nil {
			return "", "", nil, ErrContenido
		}
		return mime, ext, buf.Bytes(), nil
	}
	if strings.EqualFold(filepath.Ext(nombre), ".svg") && svgSeguro(datos) {
		return "image/svg+xml", ".svg", datos, nil
	}
	return "", "", nil, ErrTipo
}

// pdfActivo detecta PDF con acciones automáticas o contenido ejecutable.
func pdfActivo(datos []byte) bool {
	l := bytes.ToLower(datos)
	for _, m := range []string{"/javascript", "/openaction", "/launch", "/embeddedfile", "/richmedia", "/submitform"} {
		if bytes.Contains(l, []byte(m)) {
			return true
		}
	}
	// «/JS» solo cuando es el nombre completo (no un trozo de otro nombre ni de datos binarios)
	for i := 0; ; {
		j := bytes.Index(l[i:], []byte("/js"))
		if j < 0 {
			return false
		}
		k := i + j + 3
		if k >= len(l) || bytes.IndexByte([]byte(" (<[/\r\n\t>"), l[k]) >= 0 {
			return true
		}
		i = k
	}
}

// svgSeguro acepta solo SVG bien formado, sin scripts, objetos incrustados, manejadores on* ni enlaces externos.
func svgSeguro(datos []byte) bool {
	dec := xml.NewDecoder(bytes.NewReader(datos))
	dec.Strict = true
	dec.Entity = nil
	vistaRaiz := false
	for {
		tok, err := dec.Token()
		if err != nil {
			return err == io.EOF && vistaRaiz
		}
		switch t := tok.(type) {
		case xml.Directive:
			return false // DOCTYPE/ENTITY: sin entidades externas
		case xml.StartElement:
			if !vistaRaiz {
				if !strings.EqualFold(t.Name.Local, "svg") {
					return false
				}
				vistaRaiz = true
			}
			switch strings.ToLower(t.Name.Local) {
			case "script", "foreignobject", "iframe", "object", "embed", "audio", "video", "animate", "set", "handler":
				return false
			}
			for _, at := range t.Attr {
				n := strings.ToLower(at.Name.Local)
				v := strings.ToLower(strings.TrimSpace(at.Value))
				if strings.HasPrefix(n, "on") {
					return false
				}
				if (n == "href" || n == "src") && !strings.HasPrefix(v, "#") && !strings.HasPrefix(v, "data:image/png") && !strings.HasPrefix(v, "data:image/jpeg") {
					return false
				}
				if strings.Contains(v, "javascript:") || strings.Contains(v, "url(http") || strings.Contains(v, "@import") {
					return false
				}
			}
		}
	}
}

// Guardar valida y almacena un archivo en disco y registra su metadato.
func (s *Store) Guardar(ctx context.Context, a tenant.Ambito, nombre, tipo string, datos []byte, autor *int64) (*Media, error) {
	if len(datos) > MaxBytes {
		return nil, ErrTamano
	}
	if len(datos) == 0 {
		return nil, ErrVacio
	}
	mime, ext, datos, err := detectar(datos, nombre, tipo)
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
