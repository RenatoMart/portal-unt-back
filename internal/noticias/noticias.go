package noticias

import (
	"context"
	"errors"
	"fmt"
	"portal-unt-back/internal/concurrencia"
	"strings"
	"time"

	"portal-unt-back/internal/tenant"

	"portal-unt-back/internal/platform/validar"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Noticia struct {
	ID        int64   `json:"id"`
	EscuelaID int64   `json:"escuelaId"`
	Titulo    string  `json:"titulo"`
	Resumen   string  `json:"resumen"`
	Contenido string  `json:"contenido"`
	Categoria string  `json:"categoria"`
	Color     string  `json:"color"`
	ImagenURL *string `json:"imagen"`
	Enlace    string  `json:"enlace"`
	Fecha     string  `json:"fecha"` // AAAA-MM-DD
	Publicada bool    `json:"publicada"`
	Version   int     `json:"version"`
}

type Store struct{ DB *pgxpool.Pool }

func (n *Noticia) Normalizar() error {
	n.Titulo = strings.TrimSpace(n.Titulo)
	if n.Titulo == "" {
		return errors.New("el título es obligatorio")
	}
	for _, c := range []struct {
		nombre, valor string
		max           int
	}{{"título", n.Titulo, 200}, {"resumen", n.Resumen, 600}, {"contenido", n.Contenido, 50000}, {"categoría", n.Categoria, 60}} {
		if err := validar.Largo(c.nombre, c.valor, c.max); err != nil {
			return err
		}
	}
	if err := validar.URL("enlace", n.Enlace, false); err != nil {
		return err
	}
	if n.ImagenURL != nil {
		if err := validar.URL("imagen", *n.ImagenURL, false); err != nil {
			return err
		}
	}
	if n.Color == "" {
		n.Color = "primary"
	}
	if n.Color != "primary" && n.Color != "gold" && n.Color != "ink" {
		return errors.New("color debe ser primary, gold o ink")
	}
	if n.Fecha == "" {
		n.Fecha = time.Now().Format("2006-01-02")
	} else if _, err := time.Parse("2006-01-02", n.Fecha); err != nil {
		return errors.New("fecha inválida (use AAAA-MM-DD)")
	}
	return nil
}

const cols = `id, escuela_id, titulo, resumen, contenido, categoria, color, imagen_url, enlace, to_char(fecha,'YYYY-MM-DD'), publicada, version`

func scan(row pgx.Row, n *Noticia) error {
	return row.Scan(&n.ID, &n.EscuelaID, &n.Titulo, &n.Resumen, &n.Contenido, &n.Categoria, &n.Color, &n.ImagenURL, &n.Enlace, &n.Fecha, &n.Publicada, &n.Version)
}

// List devuelve las noticias de una escuela, más recientes primero.
func (s *Store) List(ctx context.Context, escuelaID int64, soloPublicadas bool, limite, desplazamiento int) ([]Noticia, int, error) {
	filtro := ` WHERE escuela_id=$1`
	if soloPublicadas {
		filtro += ` AND publicada AND fecha <= CURRENT_DATE`
	}
	var total int
	if err := s.DB.QueryRow(ctx, `SELECT count(*) FROM noticia`+filtro, escuelaID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.DB.Query(ctx, `SELECT `+cols+` FROM noticia`+filtro+` ORDER BY fecha DESC, id DESC LIMIT $2 OFFSET $3`, escuelaID, limite, desplazamiento)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Noticia{}
	for rows.Next() {
		var n Noticia
		if err := scan(rows, &n); err != nil {
			return nil, 0, err
		}
		out = append(out, n)
	}
	return out, total, rows.Err()
}

func (s *Store) Get(ctx context.Context, id int64) (*Noticia, error) {
	var n Noticia
	err := scan(s.DB.QueryRow(ctx, `SELECT `+cols+` FROM noticia WHERE id=$1`, id), &n)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, tenant.ErrNoEncontrado
	}
	return &n, err
}

func (s *Store) Create(ctx context.Context, n *Noticia) error {
	return s.DB.QueryRow(ctx, `INSERT INTO noticia (escuela_id, titulo, resumen, contenido, categoria, color, imagen_url, enlace, fecha, publicada)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
		n.EscuelaID, n.Titulo, n.Resumen, n.Contenido, n.Categoria, n.Color, n.ImagenURL, n.Enlace, n.Fecha, n.Publicada).Scan(&n.ID)
}

// Update guarda; si esperada > 0 y la fila ya cambió de versión, devuelve *concurrencia.Conflicto.
func (s *Store) Update(ctx context.Context, n *Noticia, esperada int, autor *int64) error {
	err := s.DB.QueryRow(ctx, `UPDATE noticia SET titulo=$2, resumen=$3, contenido=$4, categoria=$5, color=$6, imagen_url=$7,
		enlace=$8, fecha=$9, publicada=$10, actualizado_en=now(), version=version+1, actualizado_por=$11
		WHERE id=$1 AND ($12::int = 0 OR version=$12) RETURNING version`,
		n.ID, n.Titulo, n.Resumen, n.Contenido, n.Categoria, n.Color, n.ImagenURL, n.Enlace, n.Fecha, n.Publicada, autor, esperada).Scan(&n.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		actual, e2 := s.Get(ctx, n.ID)
		if e2 != nil {
			return e2
		}
		var por *string
		_ = s.DB.QueryRow(ctx, `SELECT u.nombre FROM noticia t JOIN usuario u ON u.id=t.actualizado_por WHERE t.id=$1`, n.ID).Scan(&por)
		c := &concurrencia.Conflicto{Version: actual.Version, Actual: actual}
		if por != nil {
			c.Por = *por
		}
		return c
	}
	return err
}

func (s *Store) Delete(ctx context.Context, id int64) error {
	tag, err := s.DB.Exec(ctx, `DELETE FROM noticia WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return tenant.ErrNoEncontrado
	}
	return nil
}

var meses = []string{"Ene", "Feb", "Mar", "Abr", "May", "Jun", "Jul", "Ago", "Sep", "Oct", "Nov", "Dic"}

var clasesColor = map[string]string{
	"primary": "bg-primary text-white",
	"gold":    "bg-gold text-ink",
	"ink":     "bg-ink text-white",
}

// Publico devuelve la noticia en la forma que consume el sitio.
func (n Noticia) Publico() map[string]any {
	fechaFmt := n.Fecha
	if t, err := time.Parse("2006-01-02", n.Fecha); err == nil {
		fechaFmt = fmt.Sprintf("%02d %s %d", t.Day(), meses[t.Month()-1], t.Year())
	}
	link := n.Enlace
	if link == "" {
		link = fmt.Sprintf("/noticias/%d", n.ID)
	}
	return map[string]any{
		"id": n.ID, "categoria": n.Categoria, "categoriaColor": clasesColor[n.Color], "color": n.Color,
		"titulo": n.Titulo, "resumen": n.Resumen, "contenido": n.Contenido, "fecha": n.Fecha,
		"fechaFormateada": fechaFmt, "link": link, "imagen": n.ImagenURL,
	}
}
