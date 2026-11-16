package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"portal-unt-back/internal/platform/memo"
	"strconv"
	"strings"
	"sync"
	"time"

	"portal-unt-back/internal/tenant"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrCredenciales = errors.New("correo o contraseña incorrectos")
	ErrToken        = errors.New("sesión inválida o vencida")
)

type Rol struct {
	Rol        string `json:"rol"`
	AmbitoTipo string `json:"ambitoTipo"`
	AmbitoID   int64  `json:"ambitoId"`
}

type Usuario struct {
	ID     int64  `json:"id"`
	Correo string `json:"correo"`
	Nombre string `json:"nombre"`
	Roles  []Rol  `json:"roles"`

	// Número de sesión vigente: un token solo vale si lleva este número (cambio de clave, desactivación o cierre de
	// sesión lo suben). Nunca sale hacia el cliente.
	SesionVersion int `json:"-"`
}

// EsSuperadmin: acceso total a la universidad completa.
func (u *Usuario) EsSuperadmin() bool {
	for _, r := range u.Roles {
		if r.Rol == "superadmin" {
			return true
		}
	}
	return false
}

// Puede indica si el usuario tiene algún rol en el ámbito o en uno de sus ancestros.
func (u *Usuario) Puede(cadena []tenant.Ambito) bool {
	if u.EsSuperadmin() {
		return true
	}
	for _, r := range u.Roles {
		for _, a := range cadena {
			if r.AmbitoTipo == a.Tipo && r.AmbitoID == a.ID {
				return true
			}
		}
	}
	return false
}

type Store struct {
	DB       *pgxpool.Pool
	sesiones memo.Cache[int64, *Usuario]
}

func (s *Store) roles(ctx context.Context, id int64) ([]Rol, error) {
	rows, err := s.DB.Query(ctx, `SELECT rol, ambito_tipo, ambito_id FROM rol_asignacion WHERE usuario_id=$1 ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Rol{}
	for rows.Next() {
		var r Rol
		if err := rows.Scan(&r.Rol, &r.AmbitoTipo, &r.AmbitoID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) Autenticar(ctx context.Context, correo, clave string) (*Usuario, error) {
	u := Usuario{}
	var hash string
	var activo bool
	err := s.DB.QueryRow(ctx, `SELECT id, correo, nombre, hash, activo, sesion_version FROM usuario WHERE lower(correo)=lower($1)`, strings.TrimSpace(correo)).
		Scan(&u.ID, &u.Correo, &u.Nombre, &hash, &activo, &u.SesionVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		_ = bcrypt.CompareHashAndPassword(hashFalso(), []byte(clave)) // mismo coste que un usuario real: no se puede distinguir «no existe» de «clave mala» por el tiempo
		return nil, ErrCredenciales
	}
	if err != nil {
		return nil, err
	}
	if !activo || bcrypt.CompareHashAndPassword([]byte(hash), []byte(clave)) != nil {
		return nil, ErrCredenciales
	}
	// Si el hash se creó con un coste menor, se renueva ahora que tenemos la clave en claro.
	if c, err := bcrypt.Cost([]byte(hash)); err == nil && c < CosteBcrypt {
		if nuevo, err := bcrypt.GenerateFromPassword([]byte(clave), CosteBcrypt); err == nil {
			_, _ = s.DB.Exec(ctx, `UPDATE usuario SET hash=$2 WHERE id=$1`, u.ID, string(nuevo))
		}
	}
	u.Roles, err = s.roles(ctx, u.ID)
	return &u, err
}

// PorID se llama en CADA petición del panel: se recuerda 30 s para no consultar la base cada vez.
func (s *Store) PorID(ctx context.Context, id int64) (*Usuario, error) {
	if u, ok := s.sesiones.Get(id); ok {
		return u, nil
	}
	u, err := s.porIDDB(ctx, id)
	if err == nil {
		s.sesiones.Set(id, u, 30*time.Second)
	}
	return u, err
}

func (s *Store) porIDDB(ctx context.Context, id int64) (*Usuario, error) {
	u := Usuario{}
	var activo bool
	err := s.DB.QueryRow(ctx, `SELECT id, correo, nombre, activo, sesion_version FROM usuario WHERE id=$1`, id).Scan(&u.ID, &u.Correo, &u.Nombre, &activo, &u.SesionVersion)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !activo) {
		return nil, ErrToken
	}
	if err != nil {
		return nil, err
	}
	u.Roles, err = s.roles(ctx, u.ID)
	return &u, err
}

// AsegurarSuperadmin crea el usuario administrador inicial si todavía no existe.
func (s *Store) AsegurarSuperadmin(ctx context.Context, correo, clave string) (bool, error) {
	if correo == "" || len(clave) < MinClave {
		return false, nil
	}
	var existe bool
	if err := s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM usuario WHERE lower(correo)=lower($1))`, correo).Scan(&existe); err != nil || existe {
		return false, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(clave), CosteBcrypt)
	if err != nil {
		return false, err
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	var id int64
	if err := tx.QueryRow(ctx, `INSERT INTO usuario (correo, nombre, hash) VALUES ($1,'Administrador',$2) RETURNING id`, correo, string(hash)).Scan(&id); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO rol_asignacion (usuario_id, rol, ambito_tipo, ambito_id)
		SELECT $1, 'superadmin', 'universidad', id FROM universidad`, id); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

// CosteBcrypt: coste mínimo de bcrypt para guardar contraseñas (OWASP recomienda ≥ 10; usamos 12).
const CosteBcrypt = 12

// MinClave: longitud mínima de contraseña.
const MinClave = 12

var (
	falsoOnce sync.Once
	falso     []byte
)

// Precalentar calcula ya el hash de relleno: sin esto, el primer intento con una cuenta inexistente tardaba el
// doble que los demás y delataba que la cuenta no existía.
func Precalentar() { hashFalso() }

func hashFalso() []byte {
	falsoOnce.Do(func() { falso, _ = bcrypt.GenerateFromPassword([]byte("no-existe"), CosteBcrypt) })
	return falso
}

const (
	emisor    = "portal-unt"
	audiencia = "panel"
)

// Tokens firma y valida la sesión del panel. La sesión va en una cookie HttpOnly (ver httpapi): el navegador la
// envía solo y el JavaScript nunca la ve. Vence por inactividad (se renueva con el uso) y tiene un tope absoluto.
type Tokens struct {
	Secreto     []byte
	Inactividad time.Duration // vida de cada token; se renueva mientras haya actividad
	Maxima      time.Duration // tope absoluto desde el inicio de sesión
}

// Sesion son los datos verificados de un token.
type Sesion struct {
	Version   int // número de sesión de la cuenta al iniciar (debe coincidir con el vigente)
	UsuarioID int64
	Inicio    time.Time // cuándo se inició la sesión (login)
	Expira    time.Time
}

type reclamos struct {
	jwt.RegisteredClaims
	Inicio  int64 `json:"ses"`
	Version int   `json:"ver"`
}

// Emitir crea un token que vence en `Inactividad`, sin pasar de `inicio + Maxima`.
func (t Tokens) Emitir(uid int64, inicio time.Time, version int) (string, time.Time, error) {
	ahora := time.Now()
	exp := ahora.Add(t.Inactividad)
	if tope := inicio.Add(t.Maxima); exp.After(tope) {
		exp = tope
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, reclamos{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: strconv.FormatInt(uid, 10), Issuer: emisor, Audience: jwt.ClaimStrings{audiencia},
			ExpiresAt: jwt.NewNumericDate(exp), IssuedAt: jwt.NewNumericDate(ahora), NotBefore: jwt.NewNumericDate(ahora.Add(-5 * time.Second)),
		},
		Inicio:  inicio.Unix(),
		Version: version,
	})
	s, err := tok.SignedString(t.Secreto)
	return s, exp, err
}

// Verificar exige firma HS256 (rechaza «alg: none» y cualquier otro algoritmo), emisor, audiencia y vencimiento.
func (t Tokens) Verificar(token string) (Sesion, error) {
	var c reclamos
	tk, err := jwt.ParseWithClaims(token, &c, func(*jwt.Token) (any, error) { return t.Secreto, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuer(emisor), jwt.WithAudience(audiencia), jwt.WithLeeway(5*time.Second))
	if err != nil || !tk.Valid {
		return Sesion{}, ErrToken
	}
	id, err := strconv.ParseInt(c.Subject, 10, 64)
	if err != nil || id <= 0 || c.Inicio <= 0 {
		return Sesion{}, ErrToken
	}
	ini := time.Unix(c.Inicio, 0)
	if time.Since(ini) > t.Maxima+time.Minute {
		return Sesion{}, ErrToken
	}
	return Sesion{UsuarioID: id, Inicio: ini, Expira: c.ExpiresAt.Time, Version: c.Version}, nil
}

// CSRF devuelve el token anti-CSRF de una sesión: HMAC de la sesión con el secreto del servidor. No se guarda en
// ningún sitio: el servidor lo recalcula en cada petición que modifica datos y lo compara con la cabecera X-CSRF-Token.
func (t Tokens) CSRF(s Sesion) string {
	m := hmac.New(sha256.New, t.Secreto)
	fmt.Fprintf(m, "csrf|%d|%d", s.UsuarioID, s.Inicio.Unix())
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// CSRFValido compara en tiempo constante.
func (t Tokens) CSRFValido(s Sesion, recibido string) bool {
	return recibido != "" && hmac.Equal([]byte(t.CSRF(s)), []byte(recibido))
}

// CrearUsuario crea (o actualiza clave y rol de) una cuenta ligada a un ámbito concreto:
// una cuenta de escuela solo ve y edita esa escuela. `slug` identifica la escuela, la facultad
// (con `facultad` = "universidad/facultad") o la universidad según `tipo`.
func (s *Store) CrearUsuario(ctx context.Context, correo, nombre, clave, rol, tipo, slug string) error {
	if len(clave) < MinClave {
		return fmt.Errorf("la contraseña debe tener al menos %d caracteres", MinClave)
	}
	var consulta string
	switch tipo {
	case "escuela":
		consulta = `SELECT id FROM escuela WHERE slug=$1`
	case "facultad":
		consulta = `SELECT id FROM facultad WHERE slug=$1 ORDER BY id LIMIT 1`
	case "universidad":
		consulta = `SELECT id FROM universidad WHERE slug=$1`
	default:
		return errors.New("ámbito debe ser escuela, facultad o universidad")
	}
	var ambitoID int64
	if err := s.DB.QueryRow(ctx, consulta, slug).Scan(&ambitoID); err != nil {
		return errors.New("no existe un ámbito " + tipo + " con slug «" + slug + "»")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(clave), CosteBcrypt)
	if err != nil {
		return err
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var id int64
	if err := tx.QueryRow(ctx, `INSERT INTO usuario (correo, nombre, hash) VALUES ($1,$2,$3)
		ON CONFLICT (correo) DO UPDATE SET nombre=EXCLUDED.nombre, hash=EXCLUDED.hash, activo=true, sesion_version=usuario.sesion_version+1 RETURNING id`,
		strings.TrimSpace(correo), nombre, string(hash)).Scan(&id); err != nil {
		return err
	}
	// La cuenta queda ligada SOLO a este ámbito: se reemplazan los roles anteriores.
	if _, err := tx.Exec(ctx, `DELETE FROM rol_asignacion WHERE usuario_id=$1`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO rol_asignacion (usuario_id, rol, ambito_tipo, ambito_id) VALUES ($1,$2,$3,$4)`, id, rol, tipo, ambitoID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// CerrarSesiones invalida todas las sesiones abiertas de la cuenta (cierre de sesión).
func (s *Store) CerrarSesiones(ctx context.Context, id int64) error {
	_, err := s.DB.Exec(ctx, `UPDATE usuario SET sesion_version=sesion_version+1 WHERE id=$1`, id)
	s.sesiones.Clear()
	return err
}

// Invalidar descarta los usuarios recordados (tras cambiar roles, clave o estado de una cuenta).
func (s *Store) Invalidar() { s.sesiones.Clear() }

// HashClave devuelve el hash bcrypt de una contraseña (mismo coste que el inicio de sesión).
func HashClave(clave string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(clave), CosteBcrypt)
	return string(h), err
}
