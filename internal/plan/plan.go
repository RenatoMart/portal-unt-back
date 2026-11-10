package plan

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"portal-unt-back/internal/tenant"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrCiclo    = errors.New("los prerrequisitos forman un ciclo")
	ErrInvalido = errors.New("datos inválidos")
)

type Plan struct {
	ID        int64   `json:"id"`
	EscuelaID int64   `json:"escuelaId"`
	Anio      int     `json:"anio"`
	Version   string  `json:"version"`
	Nombre    string  `json:"nombre"`
	Vigente   bool    `json:"vigente"`
	PdfURL    *string `json:"pdfUrl"`
	NumCursos int     `json:"numCursos"`
}

type Curso struct {
	ID            int64   `json:"id"`
	PlanID        int64   `json:"planId"`
	Codigo        string  `json:"codigo"`
	Nombre        string  `json:"nombre"`
	Area          string  `json:"area"` // general | especifico | especialidad
	Creditos      int     `json:"creditos"`
	HorasTeoria   int     `json:"horasTeoria"`
	HorasPractica int     `json:"horasPractica"`
	Ciclo         int     `json:"ciclo"`
	Electivo      bool    `json:"electivo"`
	Descripcion   string  `json:"descripcion"`
	Requisitos    []int64 `json:"requisitos"`
}

type Store struct{ DB *pgxpool.Pool }

func (c *Curso) Normalizar() error {
	c.Codigo = strings.TrimSpace(c.Codigo)
	c.Nombre = strings.TrimSpace(c.Nombre)
	if c.Codigo == "" || c.Nombre == "" {
		return errors.New("código y nombre son obligatorios")
	}
	if c.Area != "general" && c.Area != "especifico" && c.Area != "especialidad" {
		return errors.New("área debe ser general, especifico o especialidad")
	}
	if c.Ciclo < 1 || c.Ciclo > 14 || c.Creditos < 0 {
		return errors.New("ciclo (1-14) o créditos inválidos")
	}
	return nil
}

// ---- Planes ----

func (s *Store) ListPlanes(ctx context.Context, escuelaID int64) ([]Plan, error) {
	rows, err := s.DB.Query(ctx, `SELECT p.id, p.escuela_id, p.anio, p.version, p.nombre, p.vigente, p.pdf_url,
		(SELECT count(*) FROM curso c WHERE c.plan_id=p.id) FROM plan_estudios p WHERE p.escuela_id=$1 ORDER BY p.anio DESC, p.id DESC`, escuelaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Plan{}
	for rows.Next() {
		var p Plan
		if err := rows.Scan(&p.ID, &p.EscuelaID, &p.Anio, &p.Version, &p.Nombre, &p.Vigente, &p.PdfURL, &p.NumCursos); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetPlan(ctx context.Context, id int64) (*Plan, error) {
	var p Plan
	err := s.DB.QueryRow(ctx, `SELECT p.id, p.escuela_id, p.anio, p.version, p.nombre, p.vigente, p.pdf_url,
		(SELECT count(*) FROM curso c WHERE c.plan_id=p.id) FROM plan_estudios p WHERE p.id=$1`, id).
		Scan(&p.ID, &p.EscuelaID, &p.Anio, &p.Version, &p.Nombre, &p.Vigente, &p.PdfURL, &p.NumCursos)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, tenant.ErrNoEncontrado
	}
	return &p, err
}

func (s *Store) CreatePlan(ctx context.Context, p *Plan) error {
	if p.Anio < 1990 || p.Anio > 2100 {
		return errors.New("año inválido")
	}
	if p.Version == "" {
		p.Version = "1.0"
	}
	return s.DB.QueryRow(ctx, `INSERT INTO plan_estudios (escuela_id, anio, version, nombre, pdf_url) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		p.EscuelaID, p.Anio, p.Version, p.Nombre, p.PdfURL).Scan(&p.ID)
}

func (s *Store) UpdatePlan(ctx context.Context, p *Plan) error {
	tag, err := s.DB.Exec(ctx, `UPDATE plan_estudios SET anio=$2, version=$3, nombre=$4, pdf_url=$5 WHERE id=$1`,
		p.ID, p.Anio, p.Version, p.Nombre, p.PdfURL)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return tenant.ErrNoEncontrado
	}
	return nil
}

func (s *Store) DeletePlan(ctx context.Context, id int64) error {
	tag, err := s.DB.Exec(ctx, `DELETE FROM plan_estudios WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return tenant.ErrNoEncontrado
	}
	return nil
}

// SetVigente marca el plan como el vigente de su escuela (solo uno a la vez).
func (s *Store) SetVigente(ctx context.Context, id int64) error {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var esc int64
	if err := tx.QueryRow(ctx, `SELECT escuela_id FROM plan_estudios WHERE id=$1`, id).Scan(&esc); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return tenant.ErrNoEncontrado
		}
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE plan_estudios SET vigente=false WHERE escuela_id=$1 AND vigente`, esc); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE plan_estudios SET vigente=true WHERE id=$1`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ---- Cursos ----

const colsCurso = `id, plan_id, codigo, nombre, area, creditos, horas_teoria, horas_practica, ciclo, electivo, descripcion`

func scanCurso(row pgx.Row, c *Curso) error {
	return row.Scan(&c.ID, &c.PlanID, &c.Codigo, &c.Nombre, &c.Area, &c.Creditos, &c.HorasTeoria, &c.HorasPractica, &c.Ciclo, &c.Electivo, &c.Descripcion)
}

func (s *Store) Cursos(ctx context.Context, planID int64) ([]Curso, error) {
	rows, err := s.DB.Query(ctx, `SELECT `+colsCurso+` FROM curso WHERE plan_id=$1 ORDER BY ciclo, codigo`, planID)
	if err != nil {
		return nil, err
	}
	out := []Curso{}
	pos := map[int64]int{}
	for rows.Next() {
		var c Curso
		if err := scanCurso(rows, &c); err != nil {
			rows.Close()
			return nil, err
		}
		c.Requisitos = []int64{}
		pos[c.ID] = len(out)
		out = append(out, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	er, err := s.DB.Query(ctx, `SELECT p.curso_id, p.requerido_id FROM prerrequisito p JOIN curso c ON c.id=p.curso_id WHERE c.plan_id=$1 ORDER BY 1, 2`, planID)
	if err != nil {
		return nil, err
	}
	defer er.Close()
	for er.Next() {
		var cid, rid int64
		if err := er.Scan(&cid, &rid); err != nil {
			return nil, err
		}
		out[pos[cid]].Requisitos = append(out[pos[cid]].Requisitos, rid)
	}
	return out, er.Err()
}

func (s *Store) GetCurso(ctx context.Context, id int64) (*Curso, error) {
	var c Curso
	err := scanCurso(s.DB.QueryRow(ctx, `SELECT `+colsCurso+` FROM curso WHERE id=$1`, id), &c)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, tenant.ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	c.Requisitos = []int64{}
	rows, err := s.DB.Query(ctx, `SELECT requerido_id FROM prerrequisito WHERE curso_id=$1 ORDER BY 1`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var r int64
		if err := rows.Scan(&r); err != nil {
			return nil, err
		}
		c.Requisitos = append(c.Requisitos, r)
	}
	return &c, rows.Err()
}

func (s *Store) CreateCurso(ctx context.Context, c *Curso) error {
	return s.DB.QueryRow(ctx, `INSERT INTO curso (plan_id, codigo, nombre, area, creditos, horas_teoria, horas_practica, ciclo, electivo, descripcion)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
		c.PlanID, c.Codigo, c.Nombre, c.Area, c.Creditos, c.HorasTeoria, c.HorasPractica, c.Ciclo, c.Electivo, c.Descripcion).Scan(&c.ID)
}

func (s *Store) UpdateCurso(ctx context.Context, c *Curso) error {
	tag, err := s.DB.Exec(ctx, `UPDATE curso SET codigo=$2, nombre=$3, area=$4, creditos=$5, horas_teoria=$6, horas_practica=$7,
		ciclo=$8, electivo=$9, descripcion=$10 WHERE id=$1`,
		c.ID, c.Codigo, c.Nombre, c.Area, c.Creditos, c.HorasTeoria, c.HorasPractica, c.Ciclo, c.Electivo, c.Descripcion)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return tenant.ErrNoEncontrado
	}
	return nil
}

func (s *Store) DeleteCurso(ctx context.Context, id int64) error {
	tag, err := s.DB.Exec(ctx, `DELETE FROM curso WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return tenant.ErrNoEncontrado
	}
	return nil
}

// SetPrerrequisitos reemplaza los requisitos de un curso, validando que sean del
// mismo plan, distintos del propio curso y que no creen ciclos.
func (s *Store) SetPrerrequisitos(ctx context.Context, cursoID int64, requeridos []int64) error {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var planID int64
	if err := tx.QueryRow(ctx, `SELECT plan_id FROM curso WHERE id=$1`, cursoID).Scan(&planID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return tenant.ErrNoEncontrado
		}
		return err
	}
	for _, r := range requeridos {
		if r == cursoID {
			return fmt.Errorf("%w: un curso no puede ser requisito de sí mismo", ErrInvalido)
		}
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM curso WHERE id=$1 AND plan_id=$2)`, r, planID).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("%w: el curso %d no pertenece al mismo plan", ErrInvalido, r)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM prerrequisito WHERE curso_id=$1`, cursoID); err != nil {
		return err
	}
	for _, r := range requeridos {
		if _, err := tx.Exec(ctx, `INSERT INTO prerrequisito (curso_id, requerido_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, cursoID, r); err != nil {
			return err
		}
	}
	if err := verificarAciclico(ctx, tx, planID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// verificarAciclico aplica el orden topológico de Kahn sobre el grafo del plan.
func verificarAciclico(ctx context.Context, tx pgx.Tx, planID int64) error {
	rows, err := tx.Query(ctx, `SELECT p.requerido_id, p.curso_id FROM prerrequisito p JOIN curso c ON c.id=p.curso_id WHERE c.plan_id=$1`, planID)
	if err != nil {
		return err
	}
	defer rows.Close()
	siguientes := map[int64][]int64{}
	grado := map[int64]int{}
	for rows.Next() {
		var req, cur int64
		if err := rows.Scan(&req, &cur); err != nil {
			return err
		}
		siguientes[req] = append(siguientes[req], cur)
		grado[cur]++
		if _, ok := grado[req]; !ok {
			grado[req] = 0
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	cola := []int64{}
	for n, g := range grado {
		if g == 0 {
			cola = append(cola, n)
		}
	}
	visitados := 0
	for len(cola) > 0 {
		n := cola[0]
		cola = cola[1:]
		visitados++
		for _, m := range siguientes[n] {
			if grado[m]--; grado[m] == 0 {
				cola = append(cola, m)
			}
		}
	}
	if visitados != len(grado) {
		return ErrCiclo
	}
	return nil
}

// ImportCurso es una fila de importación masiva; los requisitos van por código.
type ImportCurso struct {
	Codigo        string   `json:"codigo"`
	Nombre        string   `json:"nombre"`
	Area          string   `json:"area"`
	Creditos      int      `json:"creditos"`
	HorasTeoria   int      `json:"horasTeoria"`
	HorasPractica int      `json:"horasPractica"`
	Ciclo         int      `json:"ciclo"`
	Electivo      bool     `json:"electivo"`
	Descripcion   string   `json:"descripcion"`
	Requisitos    []string `json:"requisitos"`
}

// Importar crea o actualiza cursos por código y reconstruye sus prerrequisitos en una transacción.
func (s *Store) Importar(ctx context.Context, planID int64, items []ImportCurso) error {
	if len(items) == 0 || len(items) > 200 {
		return fmt.Errorf("%w: se esperan entre 1 y 200 cursos", ErrInvalido)
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	ids := map[string]int64{}
	for _, it := range items {
		c := Curso{Codigo: it.Codigo, Nombre: it.Nombre, Area: it.Area, Creditos: it.Creditos, Ciclo: it.Ciclo}
		if err := c.Normalizar(); err != nil {
			return fmt.Errorf("%w: curso %q: %v", ErrInvalido, it.Codigo, err)
		}
		var id int64
		err := tx.QueryRow(ctx, `INSERT INTO curso (plan_id, codigo, nombre, area, creditos, horas_teoria, horas_practica, ciclo, electivo, descripcion)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			ON CONFLICT (plan_id, codigo) DO UPDATE SET nombre=EXCLUDED.nombre, area=EXCLUDED.area, creditos=EXCLUDED.creditos,
			horas_teoria=EXCLUDED.horas_teoria, horas_practica=EXCLUDED.horas_practica, ciclo=EXCLUDED.ciclo,
			electivo=EXCLUDED.electivo, descripcion=EXCLUDED.descripcion RETURNING id`,
			planID, c.Codigo, c.Nombre, c.Area, c.Creditos, it.HorasTeoria, it.HorasPractica, c.Ciclo, it.Electivo, it.Descripcion).Scan(&id)
		if err != nil {
			return err
		}
		ids[c.Codigo] = id
	}
	for _, it := range items {
		cid := ids[strings.TrimSpace(it.Codigo)]
		if _, err := tx.Exec(ctx, `DELETE FROM prerrequisito WHERE curso_id=$1`, cid); err != nil {
			return err
		}
		for _, cod := range it.Requisitos {
			rid, ok := ids[strings.TrimSpace(cod)]
			if !ok {
				return fmt.Errorf("%w: el curso %q pide el requisito %q que no está en la importación", ErrInvalido, it.Codigo, cod)
			}
			if rid == cid {
				return fmt.Errorf("%w: el curso %q no puede ser requisito de sí mismo", ErrInvalido, it.Codigo)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO prerrequisito (curso_id, requerido_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, cid, rid); err != nil {
				return err
			}
		}
	}
	if err := verificarAciclico(ctx, tx, planID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

var romanos = []string{"", "I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII", "XIII", "XIV"}

// Malla devuelve el plan vigente en la forma que consume el sitio (o nil si no hay).
func (s *Store) Malla(ctx context.Context, escuelaID int64) (map[string]any, error) {
	var p Plan
	err := s.DB.QueryRow(ctx, `SELECT id, anio, version, nombre, pdf_url FROM plan_estudios WHERE escuela_id=$1 AND vigente`, escuelaID).
		Scan(&p.ID, &p.Anio, &p.Version, &p.Nombre, &p.PdfURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	cursos, err := s.Cursos(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	codigo := map[int64]string{}
	for _, c := range cursos {
		codigo[c.ID] = c.Codigo
	}
	outCursos := make([]map[string]any, 0, len(cursos))
	edges := []map[string]string{}
	for _, c := range cursos {
		outCursos = append(outCursos, map[string]any{
			"id": c.Codigo, "name": c.Nombre, "type": c.Area, "credits": c.Creditos, "hoursT": c.HorasTeoria,
			"hoursP": c.HorasPractica, "cycle": "Ciclo " + romanos[c.Ciclo], "isElective": c.Electivo, "description": c.Descripcion,
		})
		for _, r := range c.Requisitos {
			edges = append(edges, map[string]string{"source": codigo[r], "target": c.Codigo})
		}
	}
	return map[string]any{
		"anio": p.Anio, "version": p.Version, "nombre": p.Nombre, "pdf": p.PdfURL,
		"cursos": outCursos, "prerrequisitos": edges,
	}, nil
}
