package tenant

import (
	"time"

	"context"
	"errors"
	"portal-unt-back/internal/platform/memo"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNoEncontrado = errors.New("no encontrado")

const (
	Universidad = "universidad"
	Facultad    = "facultad"
	Escuela     = "escuela"
)

// Ambito identifica un nivel de la jerarquía donde vive contenido.
type Ambito struct {
	Tipo string `json:"tipo"`
	ID   int64  `json:"id"`
}

func TipoValido(t string) bool { return t == Universidad || t == Facultad || t == Escuela }

type EscuelaInfo struct {
	ID                int64  `json:"id"`
	Slug              string `json:"slug"`
	Nombre            string `json:"nombre"`
	Dominio           string `json:"dominio"`
	FacultadID        int64  `json:"facultadId"`
	FacultadNombre    string `json:"facultadNombre"`
	UniversidadID     int64  `json:"universidadId"`
	UniversidadNombre string `json:"universidadNombre"`
}

type Store struct {
	DB       *pgxpool.Pool
	cadenas  memo.Cache[Ambito, []Ambito]
	arbol    memo.Cache[bool, []NodoUniversidad]
	dominios memo.Cache[bool, []string]
}

const selEscuela = `SELECT e.id, e.slug, e.nombre, e.dominio, f.id, f.nombre, u.id, u.nombre
	FROM escuela e JOIN facultad f ON f.id=e.facultad_id JOIN universidad u ON u.id=f.universidad_id`

func scanEscuela(row pgx.Row) (*EscuelaInfo, error) {
	var e EscuelaInfo
	err := row.Scan(&e.ID, &e.Slug, &e.Nombre, &e.Dominio, &e.FacultadID, &e.FacultadNombre, &e.UniversidadID, &e.UniversidadNombre)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNoEncontrado
	}
	return &e, err
}

func (s *Store) EscuelaBySlug(ctx context.Context, slug string) (*EscuelaInfo, error) {
	return scanEscuela(s.DB.QueryRow(ctx, selEscuela+` WHERE e.slug=$1 AND e.activa`, slug))
}

func (s *Store) EscuelaByID(ctx context.Context, id int64) (*EscuelaInfo, error) {
	return scanEscuela(s.DB.QueryRow(ctx, selEscuela+` WHERE e.id=$1`, id))
}

// Cadena devuelve el ámbito y sus ancestros, del más general al más específico
// (universidad, facultad, escuela): el orden en que se fusiona el contenido.
// Cadena: la jerarquía casi nunca cambia, así que se recuerda 10 min (ahorra 1-2 consultas por petición).
func (s *Store) Cadena(ctx context.Context, a Ambito) ([]Ambito, error) {
	if c, ok := s.cadenas.Get(a); ok {
		return c, nil
	}
	c, err := s.cadenaDB(ctx, a)
	if err == nil {
		s.cadenas.Set(a, c, 10*time.Minute)
	}
	return c, err
}

func (s *Store) cadenaDB(ctx context.Context, a Ambito) ([]Ambito, error) {
	switch a.Tipo {
	case Universidad:
		var id int64
		if err := s.DB.QueryRow(ctx, `SELECT id FROM universidad WHERE id=$1`, a.ID).Scan(&id); err != nil {
			return nil, mapNoRows(err)
		}
		return []Ambito{{Universidad, id}}, nil
	case Facultad:
		var uid int64
		if err := s.DB.QueryRow(ctx, `SELECT universidad_id FROM facultad WHERE id=$1`, a.ID).Scan(&uid); err != nil {
			return nil, mapNoRows(err)
		}
		return []Ambito{{Universidad, uid}, {Facultad, a.ID}}, nil
	case Escuela:
		var fid, uid int64
		if err := s.DB.QueryRow(ctx, `SELECT f.id, f.universidad_id FROM escuela e JOIN facultad f ON f.id=e.facultad_id WHERE e.id=$1`, a.ID).Scan(&fid, &uid); err != nil {
			return nil, mapNoRows(err)
		}
		return []Ambito{{Universidad, uid}, {Facultad, fid}, {Escuela, a.ID}}, nil
	}
	return nil, ErrNoEncontrado
}

func mapNoRows(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoEncontrado
	}
	return err
}

type NodoEscuela struct {
	ID      int64  `json:"id"`
	Slug    string `json:"slug"`
	Nombre  string `json:"nombre"`
	Dominio string `json:"dominio"`
}
type NodoFacultad struct {
	ID       int64         `json:"id"`
	Nombre   string        `json:"nombre"`
	Escuelas []NodoEscuela `json:"escuelas"`
}
type NodoUniversidad struct {
	ID         int64          `json:"id"`
	Nombre     string         `json:"nombre"`
	Siglas     string         `json:"siglas"`
	Facultades []NodoFacultad `json:"facultades"`
}

// Arbol devuelve toda la jerarquía; el llamador filtra según permisos.
func (s *Store) Arbol(ctx context.Context) ([]NodoUniversidad, error) {
	if t, ok := s.arbol.Get(true); ok {
		return t, nil
	}
	t, err := s.arbolDB(ctx)
	if err == nil {
		s.arbol.Set(true, t, 60*time.Second)
	}
	return t, err
}

func (s *Store) arbolDB(ctx context.Context) ([]NodoUniversidad, error) {
	rows, err := s.DB.Query(ctx, `SELECT u.id, u.nombre, u.siglas, f.id, f.nombre, e.id, e.slug, e.nombre, e.dominio
		FROM universidad u
		LEFT JOIN facultad f ON f.universidad_id=u.id AND f.activa
		LEFT JOIN escuela e ON e.facultad_id=f.id AND e.activa
		WHERE u.activa ORDER BY u.nombre, f.nombre, e.nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []NodoUniversidad
	for rows.Next() {
		var (
			uid                int64
			uNombre            string
			uSiglas            string
			fid, eid           *int64
			fNombre            *string
			eSlug, eNomb, eDom *string
		)
		if err := rows.Scan(&uid, &uNombre, &uSiglas, &fid, &fNombre, &eid, &eSlug, &eNomb, &eDom); err != nil {
			return nil, err
		}
		if len(out) == 0 || out[len(out)-1].ID != uid {
			out = append(out, NodoUniversidad{ID: uid, Nombre: uNombre, Siglas: uSiglas, Facultades: []NodoFacultad{}})
		}
		u := &out[len(out)-1]
		if fid == nil {
			continue
		}
		if len(u.Facultades) == 0 || u.Facultades[len(u.Facultades)-1].ID != *fid {
			u.Facultades = append(u.Facultades, NodoFacultad{ID: *fid, Nombre: *fNombre, Escuelas: []NodoEscuela{}})
		}
		if eid != nil {
			f := &u.Facultades[len(u.Facultades)-1]
			f.Escuelas = append(f.Escuelas, NodoEscuela{ID: *eid, Slug: *eSlug, Nombre: *eNomb, Dominio: *eDom})
		}
	}
	return out, rows.Err()
}

// Invalidar descarta las cachés de jerarquía (tras crear o renombrar facultades y escuelas).
func (s *Store) Invalidar() {
	s.arbol.Clear()
	s.dominios.Clear()
	s.cadenas.Clear()
}

// Dominios devuelve los sitios (orígenes) registrados por las escuelas activas; se recuerdan 60 s.
// Sirven para permitir su conexión con la API y su vista previa en el panel sin tocar la configuración.
func (s *Store) Dominios() []string {
	if d, ok := s.dominios.Get(true); ok {
		return d
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	rows, err := s.DB.Query(ctx, `SELECT DISTINCT dominio FROM escuela WHERE activa AND dominio <> ''`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var d string
		if rows.Scan(&d) == nil {
			out = append(out, d)
		}
	}
	s.dominios.Set(true, out, 60*time.Second)
	return out
}

// DominioPermitido indica si `origen` es el sitio de alguna escuela.
func (s *Store) DominioPermitido(origen string) bool {
	for _, d := range s.Dominios() {
		if d == origen {
			return true
		}
	}
	return false
}
