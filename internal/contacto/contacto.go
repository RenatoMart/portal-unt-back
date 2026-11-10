package contacto

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"portal-unt-back/internal/tenant"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Consulta struct {
	ID        int64     `json:"id"`
	EscuelaID int64     `json:"escuelaId"`
	Nombre    string    `json:"nombre"`
	Correo    string    `json:"correo"`
	Asunto    string    `json:"asunto"`
	Mensaje   string    `json:"mensaje"`
	Estado    string    `json:"estado"`
	Respuesta string    `json:"respuesta"`
	CreadoEn  time.Time `json:"creadoEn"`
}

type Entrada struct {
	Nombre   string `json:"nombre"`
	Correo   string `json:"correo"`
	Asunto   string `json:"asunto"`
	Mensaje  string `json:"mensaje"`
	SitioWeb string `json:"sitio_web"` // honeypot: los humanos lo dejan vacío
}

type Store struct{ DB *pgxpool.Pool }

var ErrValidacion = errors.New("validación")

func (e *Entrada) Validar() error {
	e.Nombre, e.Correo, e.Asunto, e.Mensaje = strings.TrimSpace(e.Nombre), strings.TrimSpace(e.Correo), strings.TrimSpace(e.Asunto), strings.TrimSpace(e.Mensaje)
	if e.Nombre == "" || utf8.RuneCountInString(e.Nombre) > 120 {
		return errors.New("el nombre es obligatorio (máx. 120 caracteres)")
	}
	if _, err := mail.ParseAddress(e.Correo); err != nil || len(e.Correo) > 160 {
		return errors.New("correo inválido")
	}
	if utf8.RuneCountInString(e.Asunto) > 160 {
		return errors.New("el asunto es muy largo (máx. 160)")
	}
	if n := utf8.RuneCountInString(e.Mensaje); n < 5 || n > 4000 {
		return errors.New("el mensaje debe tener entre 5 y 4000 caracteres")
	}
	return nil
}

func (s *Store) Crear(ctx context.Context, escuelaID int64, e Entrada) error {
	_, err := s.DB.Exec(ctx, `INSERT INTO consulta_contacto (escuela_id, nombre, correo, asunto, mensaje) VALUES ($1,$2,$3,$4,$5)`,
		escuelaID, e.Nombre, e.Correo, e.Asunto, e.Mensaje)
	return err
}

func (s *Store) List(ctx context.Context, escuelaID int64, estado string) ([]Consulta, error) {
	q := `SELECT id, escuela_id, nombre, correo, asunto, mensaje, estado, respuesta, creado_en FROM consulta_contacto WHERE escuela_id=$1`
	args := []any{escuelaID}
	if estado != "" {
		q += ` AND estado=$2`
		args = append(args, estado)
	}
	rows, err := s.DB.Query(ctx, q+` ORDER BY creado_en DESC LIMIT 500`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Consulta{}
	for rows.Next() {
		var c Consulta
		if err := rows.Scan(&c.ID, &c.EscuelaID, &c.Nombre, &c.Correo, &c.Asunto, &c.Mensaje, &c.Estado, &c.Respuesta, &c.CreadoEn); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) EscuelaDe(ctx context.Context, id int64) (int64, error) {
	var e int64
	err := s.DB.QueryRow(ctx, `SELECT escuela_id FROM consulta_contacto WHERE id=$1`, id).Scan(&e)
	if err != nil {
		return 0, tenant.ErrNoEncontrado
	}
	return e, nil
}

// ErrTransicion indica un cambio de estado que el flujo no permite (o que otra persona ya hizo antes).
var ErrTransicion = errors.New("cambio de estado no permitido")

// transiciones es el flujo de una consulta: desde cada estado, a cuáles se puede pasar.
//
//	recibida → en_atencion → atendida
//	recibida | en_atencion → descartada
//	atendida → en_atencion (reabrir) · descartada → recibida (recuperar)
var transiciones = map[string][]string{
	"recibida":    {"en_atencion", "atendida", "descartada"},
	"en_atencion": {"atendida", "descartada"},
	"atendida":    {"en_atencion"},
	"descartada":  {"recibida"},
}

// origenesDe devuelve los estados desde los que se puede llegar a `nuevo` (incluido él mismo:
// guardar solo la nota sin cambiar de estado siempre vale).
func origenesDe(nuevo string) []string {
	if _, ok := transiciones[nuevo]; !ok {
		return nil
	}
	out := []string{nuevo}
	for desde, hacia := range transiciones {
		for _, h := range hacia {
			if h == nuevo {
				out = append(out, desde)
			}
		}
	}
	return out
}

// CambiarEstado aplica una transición de forma atómica: una sola sentencia comprueba la escuela,
// el estado de partida y escribe. Si dos personas lo intentan a la vez, solo vale la transición
// que siga siendo legal; nunca queda un estado intermedio.
func (s *Store) CambiarEstado(ctx context.Context, id, escuelaID int64, nuevo, respuesta string) error {
	origenes := origenesDe(nuevo)
	if origenes == nil {
		return fmt.Errorf("%w: estado desconocido", ErrTransicion)
	}
	if utf8.RuneCountInString(respuesta) > 4000 {
		return fmt.Errorf("%w: la nota es muy larga (máx. 4000)", ErrTransicion)
	}
	tag, err := s.DB.Exec(ctx, `UPDATE consulta_contacto SET estado=$3, respuesta=$4, actualizado_en=now()
		WHERE id=$1 AND escuela_id=$2 AND estado = ANY($5)`, id, escuelaID, nuevo, respuesta, origenes)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 1 {
		return nil
	}
	// No se escribió nada: o no existe (en esta escuela) o el estado actual no permite el cambio.
	var actual string
	if err := s.DB.QueryRow(ctx, `SELECT estado FROM consulta_contacto WHERE id=$1 AND escuela_id=$2`, id, escuelaID).Scan(&actual); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return tenant.ErrNoEncontrado
		}
		return err
	}
	return fmt.Errorf("%w: de «%s» no se puede pasar a «%s»", ErrTransicion, actual, nuevo)
}
