package docentes

import (
	"context"
	"errors"
	"portal-unt-back/internal/concurrencia"
	"strings"

	"portal-unt-back/internal/tenant"

	"portal-unt-back/internal/platform/validar"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Docente struct {
	ID               int64    `json:"id"`
	EscuelaID        int64    `json:"escuelaId"`
	Nombre           string   `json:"nombre"`
	Grado            string   `json:"grado"`
	Departamento     string   `json:"departamento"`
	CursoPrincipal   string   `json:"cursoPrincipal"`
	Condicion        *string  `json:"condicion"`
	EsInvestigador   bool     `json:"investigador"`
	CategoriaRenacyt *string  `json:"categoriaInvestigacion"`
	FotoURL          *string  `json:"foto"`
	FotoPosicion     *string  `json:"fotoPosicion"`
	Orden            int      `json:"orden"`
	Publicado        bool     `json:"publicado"`
	Version          int      `json:"version"`
	Especialidades   []string `json:"especialidades"`
}

type Store struct{ DB *pgxpool.Pool }

var ErrInvalido = errors.New("datos de docente inválidos")

func (d *Docente) Normalizar() error {
	d.Nombre = strings.TrimSpace(d.Nombre)
	if d.Nombre == "" {
		return errors.New("el nombre es obligatorio")
	}
	if d.Condicion != nil && *d.Condicion != "Nombrado" && *d.Condicion != "Contratado" {
		return errors.New("condición debe ser Nombrado o Contratado")
	}
	if !d.EsInvestigador {
		d.CategoriaRenacyt = nil
	}
	for _, c := range []struct {
		nombre, valor string
		max           int
	}{{"nombre", d.Nombre, 160}, {"grado", d.Grado, 160}, {"departamento", d.Departamento, 160}, {"curso principal", d.CursoPrincipal, 200}} {
		if err := validar.Largo(c.nombre, c.valor, c.max); err != nil {
			return err
		}
	}
	if len(d.Especialidades) > 30 {
		return errors.New("máximo 30 especialidades")
	}
	for _, e := range d.Especialidades {
		if err := validar.Largo("especialidad", e, 120); err != nil {
			return err
		}
	}
	if d.FotoURL != nil {
		if err := validar.URL("foto", *d.FotoURL, false); err != nil {
			return err
		}
	}
	esp := make([]string, 0, len(d.Especialidades))
	for _, e := range d.Especialidades {
		if e = strings.TrimSpace(e); e != "" {
			esp = append(esp, e)
		}
	}
	d.Especialidades = esp
	return nil
}

const cols = `id, escuela_id, nombre, grado, departamento, curso_principal, condicion, es_investigador,
	categoria_renacyt, foto_url, foto_posicion, orden, publicado, version`

func scan(row pgx.Row, d *Docente) error {
	return row.Scan(&d.ID, &d.EscuelaID, &d.Nombre, &d.Grado, &d.Departamento, &d.CursoPrincipal, &d.Condicion,
		&d.EsInvestigador, &d.CategoriaRenacyt, &d.FotoURL, &d.FotoPosicion, &d.Orden, &d.Publicado, &d.Version)
}

func (s *Store) List(ctx context.Context, escuelaID int64, soloPublicados bool) ([]Docente, error) {
	q := `SELECT ` + cols + ` FROM docente WHERE escuela_id=$1`
	if soloPublicados {
		q += ` AND publicado`
	}
	rows, err := s.DB.Query(ctx, q+` ORDER BY orden, id`, escuelaID)
	if err != nil {
		return nil, err
	}
	out := []Docente{}
	var ids []int64
	for rows.Next() {
		var d Docente
		if err := scan(rows, &d); err != nil {
			rows.Close()
			return nil, err
		}
		d.Especialidades = []string{}
		out = append(out, d)
		ids = append(ids, d.ID)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return out, nil
	}
	er, err := s.DB.Query(ctx, `SELECT docente_id, especialidad FROM docente_especialidad WHERE docente_id = ANY($1) ORDER BY docente_id, orden`, ids)
	if err != nil {
		return nil, err
	}
	defer er.Close()
	pos := map[int64]int{}
	for i, d := range out {
		pos[d.ID] = i
	}
	for er.Next() {
		var id int64
		var e string
		if err := er.Scan(&id, &e); err != nil {
			return nil, err
		}
		out[pos[id]].Especialidades = append(out[pos[id]].Especialidades, e)
	}
	return out, er.Err()
}

func (s *Store) Get(ctx context.Context, id int64) (*Docente, error) {
	var d Docente
	err := scan(s.DB.QueryRow(ctx, `SELECT `+cols+` FROM docente WHERE id=$1`, id), &d)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, tenant.ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	d.Especialidades = []string{}
	rows, err := s.DB.Query(ctx, `SELECT especialidad FROM docente_especialidad WHERE docente_id=$1 ORDER BY orden`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var e string
		if err := rows.Scan(&e); err != nil {
			return nil, err
		}
		d.Especialidades = append(d.Especialidades, e)
	}
	return &d, rows.Err()
}

func (s *Store) Create(ctx context.Context, d *Docente) error {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	err = tx.QueryRow(ctx, `INSERT INTO docente (escuela_id, nombre, grado, departamento, curso_principal, condicion,
		es_investigador, categoria_renacyt, foto_url, foto_posicion, orden, publicado)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id`,
		d.EscuelaID, d.Nombre, d.Grado, d.Departamento, d.CursoPrincipal, d.Condicion, d.EsInvestigador,
		d.CategoriaRenacyt, d.FotoURL, d.FotoPosicion, d.Orden, d.Publicado).Scan(&d.ID)
	if err != nil {
		return err
	}
	if err := guardarEspecialidades(ctx, tx, d); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Update guarda; si esperada > 0 y la fila ya cambió de versión, devuelve *concurrencia.Conflicto.
func (s *Store) Update(ctx context.Context, d *Docente, esperada int, autor *int64) error {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	err = tx.QueryRow(ctx, `UPDATE docente SET nombre=$2, grado=$3, departamento=$4, curso_principal=$5, condicion=$6,
		es_investigador=$7, categoria_renacyt=$8, foto_url=$9, foto_posicion=$10, orden=$11, publicado=$12, actualizado_en=now(),
		version=version+1, actualizado_por=$13
		WHERE id=$1 AND ($14::int = 0 OR version=$14) RETURNING version`, d.ID, d.Nombre, d.Grado, d.Departamento, d.CursoPrincipal, d.Condicion, d.EsInvestigador,
		d.CategoriaRenacyt, d.FotoURL, d.FotoPosicion, d.Orden, d.Publicado, autor, esperada).Scan(&d.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		actual, e2 := s.Get(ctx, d.ID)
		if e2 != nil {
			return e2 // no existe
		}
		return &concurrencia.Conflicto{Version: actual.Version, Actual: actual, Por: s.quien(ctx, d.ID)}
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM docente_especialidad WHERE docente_id=$1`, d.ID); err != nil {
		return err
	}
	if err := guardarEspecialidades(ctx, tx, d); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func guardarEspecialidades(ctx context.Context, tx pgx.Tx, d *Docente) error {
	for i, e := range d.Especialidades {
		if _, err := tx.Exec(ctx, `INSERT INTO docente_especialidad (docente_id, orden, especialidad) VALUES ($1,$2,$3)`, d.ID, i, e); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) Delete(ctx context.Context, id int64) error {
	tag, err := s.DB.Exec(ctx, `DELETE FROM docente WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return tenant.ErrNoEncontrado
	}
	return nil
}

// Publico devuelve los docentes en la forma que consume el sitio.
func Publico(lista []Docente) []map[string]any {
	out := make([]map[string]any, 0, len(lista))
	for _, d := range lista {
		m := map[string]any{
			"nombre": d.Nombre, "grado": d.Grado, "departamento": d.Departamento, "cursoPrincipal": d.CursoPrincipal,
			"especialidades": d.Especialidades, "foto": d.FotoURL, "investigador": d.EsInvestigador,
		}
		if d.FotoPosicion != nil {
			m["fotoPosicion"] = *d.FotoPosicion
		}
		if d.CategoriaRenacyt != nil {
			m["categoriaInvestigacion"] = *d.CategoriaRenacyt
		}
		if d.Condicion != nil {
			m["condicion"] = *d.Condicion
		}
		out = append(out, m)
	}
	return out
}

// quien devuelve el nombre de quien guardó por última vez (consulta fija: nada de SQL armado con texto).
func (s *Store) quien(ctx context.Context, id int64) string {
	var n *string
	_ = s.DB.QueryRow(ctx, `SELECT u.nombre FROM docente t JOIN usuario u ON u.id=t.actualizado_por WHERE t.id=$1`, id).Scan(&n)
	if n == nil {
		return ""
	}
	return *n
}

// Etiqueta es el nombre con que se muestra al docente en las autoridades: «grado nombre».
func Etiqueta(d Docente) string {
	return strings.TrimSpace(strings.TrimSpace(d.Grado) + " " + strings.TrimSpace(d.Nombre))
}
