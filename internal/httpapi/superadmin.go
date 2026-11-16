package httpapi

import (
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
	"portal-unt-back/internal/auth"
	"portal-unt-back/internal/platform/httpx"

	"github.com/jackc/pgx/v5"
)

// soloSuperadmin protege las rutas del panel de administración general: únicamente la cuenta superadministradora.
func (a *API) soloSuperadmin(h http.HandlerFunc) http.HandlerFunc {
	return a.autenticado(func(w http.ResponseWriter, r *http.Request) {
		if !usuarioDe(r).EsSuperadmin() {
			auditar(r, "acceso denegado a administración general", "usuario="+usuarioDe(r).Correo)
			httpx.Error(w, http.StatusForbidden, "solo el superadministrador puede hacer esto")
			return
		}
		h(w, r)
	})
}

// reHostSitio: dominio (letras, números, guiones y puntos) con puerto opcional.
var reHostSitio = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]{0,251}[A-Za-z0-9])?(:[0-9]{1,5})?$`)

var reSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// slugDe convierte «Ingeniería Civil» en «ingenieria-civil».
func slugDe(s string) string {
	t, _, _ := transform.String(transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC), strings.ToLower(s))
	var b strings.Builder
	guion := false
	for _, c := range t {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteRune(c)
			guion = false
		} else if !guion && b.Len() > 0 {
			b.WriteByte('-')
			guion = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// ---- Escuelas ----

type escuelaResumen struct {
	ID              int64      `json:"id"`
	Slug            string     `json:"slug"`
	Nombre          string     `json:"nombre"`
	Activa          bool       `json:"activa"`
	Dominio         string     `json:"dominio"`
	FacultadID      int64      `json:"facultadId"`
	FacultadNombre  string     `json:"facultadNombre"`
	Universidad     string     `json:"universidad"`
	Docentes        int        `json:"docentes"`
	Noticias        int        `json:"noticias"`
	Secciones       int        `json:"secciones"`
	ConsultasNuevas int        `json:"consultasNuevas"`
	Cuentas         int        `json:"cuentas"`
	UltimoCambio    *time.Time `json:"ultimoCambio"`
}

func (a *API) adminEscuelas(w http.ResponseWriter, r *http.Request) {
	rows, err := a.Auth.DB.Query(r.Context(), `
		SELECT e.id, e.slug, e.nombre, e.activa, e.dominio, f.id, f.nombre, u.nombre,
		  (SELECT count(*) FROM docente d WHERE d.escuela_id=e.id),
		  (SELECT count(*) FROM noticia n WHERE n.escuela_id=e.id AND n.publicada),
		  (SELECT count(*) FROM contenido c WHERE c.ambito_tipo='escuela' AND c.ambito_id=e.id),
		  (SELECT count(*) FROM consulta_contacto q WHERE q.escuela_id=e.id AND q.estado='recibida'),
		  (SELECT count(DISTINCT ra.usuario_id) FROM rol_asignacion ra WHERE ra.ambito_tipo='escuela' AND ra.ambito_id=e.id),
		  (SELECT max(c.actualizado_en) FROM contenido c WHERE c.ambito_tipo='escuela' AND c.ambito_id=e.id)
		FROM escuela e JOIN facultad f ON f.id=e.facultad_id JOIN universidad u ON u.id=f.universidad_id
		ORDER BY u.nombre, f.nombre, e.nombre`)
	if err != nil {
		a.fallo(w, err)
		return
	}
	defer rows.Close()
	out := []escuelaResumen{}
	for rows.Next() {
		var e escuelaResumen
		if err := rows.Scan(&e.ID, &e.Slug, &e.Nombre, &e.Activa, &e.Dominio, &e.FacultadID, &e.FacultadNombre, &e.Universidad,
			&e.Docentes, &e.Noticias, &e.Secciones, &e.ConsultasNuevas, &e.Cuentas, &e.UltimoCambio); err != nil {
			a.fallo(w, err)
			return
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		a.fallo(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (a *API) cambioJerarquia() {
	a.Tenant.Invalidar()
	a.Auth.Invalidar()
	a.invalidar()
}

func (a *API) adminFacultadCrear(w http.ResponseWriter, r *http.Request) {
	var in struct {
		UniversidadID int64  `json:"universidadId"`
		Nombre        string `json:"nombre"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	in.Nombre = strings.TrimSpace(in.Nombre)
	slug := slugDe(in.Nombre)
	if in.Nombre == "" || len(in.Nombre) > 120 || slug == "" {
		httpx.Error(w, http.StatusUnprocessableEntity, "escribe el nombre de la facultad")
		return
	}
	var id int64
	err := a.Auth.DB.QueryRow(r.Context(), `INSERT INTO facultad (universidad_id, slug, nombre) VALUES ($1,$2,$3) RETURNING id`, in.UniversidadID, slug, in.Nombre).Scan(&id)
	if err != nil {
		a.fallo(w, err)
		return
	}
	a.cambioJerarquia()
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": id, "slug": slug})
}

func (a *API) adminEscuelaCrear(w http.ResponseWriter, r *http.Request) {
	var in struct {
		FacultadID int64  `json:"facultadId"`
		Nombre     string `json:"nombre"`
		Slug       string `json:"slug"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	in.Nombre = strings.TrimSpace(in.Nombre)
	in.Slug = strings.TrimSpace(in.Slug)
	if in.Slug == "" {
		in.Slug = slugDe(in.Nombre)
	}
	if in.Nombre == "" || len(in.Nombre) > 120 {
		httpx.Error(w, http.StatusUnprocessableEntity, "escribe el nombre de la escuela")
		return
	}
	if len(in.Slug) > 60 || !reSlug.MatchString(in.Slug) {
		httpx.Error(w, http.StatusUnprocessableEntity, "el identificador solo admite minúsculas, números y guiones (por ejemplo ingenieria-civil)")
		return
	}
	var id int64
	err := a.Auth.DB.QueryRow(r.Context(), `INSERT INTO escuela (facultad_id, slug, nombre) VALUES ($1,$2,$3) RETURNING id`, in.FacultadID, in.Slug, in.Nombre).Scan(&id)
	if err != nil {
		a.fallo(w, err)
		return
	}
	a.cambioJerarquia()
	auditar(r, "escuela creada", in.Slug)
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": id, "slug": in.Slug})
}

func (a *API) adminEscuelaActualizar(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "identificador inválido")
		return
	}
	var in struct {
		Nombre  string `json:"nombre"`
		Activa  bool   `json:"activa"`
		Dominio string `json:"dominio"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	in.Nombre = strings.TrimSpace(in.Nombre)
	if in.Nombre == "" || len(in.Nombre) > 120 {
		httpx.Error(w, http.StatusUnprocessableEntity, "escribe el nombre de la escuela")
		return
	}
	dominio, err := origenDeSitio(in.Dominio)
	if err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	tag, err := a.Auth.DB.Exec(r.Context(), `UPDATE escuela SET nombre=$2, activa=$3, dominio=$4 WHERE id=$1`, id, in.Nombre, in.Activa, dominio)
	if err != nil {
		a.fallo(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "no encontrado")
		return
	}
	a.cambioJerarquia()
	auditar(r, "escuela actualizada", in.Nombre)
	w.WriteHeader(http.StatusNoContent)
}

// ---- Cuentas ----

type cuentaRol struct {
	Rol          string `json:"rol"`
	AmbitoTipo   string `json:"ambitoTipo"`
	AmbitoID     int64  `json:"ambitoId"`
	AmbitoNombre string `json:"ambitoNombre"`
}
type cuenta struct {
	ID     int64       `json:"id"`
	Correo string      `json:"correo"`
	Nombre string      `json:"nombre"`
	Activo bool        `json:"activo"`
	Roles  []cuentaRol `json:"roles"`
}

func (a *API) adminCuentas(w http.ResponseWriter, r *http.Request) {
	rows, err := a.Auth.DB.Query(r.Context(), `
		SELECT u.id, u.correo, u.nombre, u.activo, ra.rol, ra.ambito_tipo, ra.ambito_id,
		  COALESCE(CASE ra.ambito_tipo WHEN 'escuela' THEN e.nombre WHEN 'facultad' THEN f.nombre ELSE un.nombre END, '')
		FROM usuario u
		LEFT JOIN rol_asignacion ra ON ra.usuario_id=u.id
		LEFT JOIN escuela e ON ra.ambito_tipo='escuela' AND e.id=ra.ambito_id
		LEFT JOIN facultad f ON ra.ambito_tipo='facultad' AND f.id=ra.ambito_id
		LEFT JOIN universidad un ON ra.ambito_tipo='universidad' AND un.id=ra.ambito_id
		ORDER BY u.nombre, u.id, ra.id`)
	if err != nil {
		a.fallo(w, err)
		return
	}
	defer rows.Close()
	out := []cuenta{}
	for rows.Next() {
		var (
			c      cuenta
			rol, t *string
			amb    *int64
			nom    string
		)
		if err := rows.Scan(&c.ID, &c.Correo, &c.Nombre, &c.Activo, &rol, &t, &amb, &nom); err != nil {
			a.fallo(w, err)
			return
		}
		if len(out) == 0 || out[len(out)-1].ID != c.ID {
			c.Roles = []cuentaRol{}
			out = append(out, c)
		}
		if rol != nil {
			cc := &out[len(out)-1]
			cc.Roles = append(cc.Roles, cuentaRol{Rol: *rol, AmbitoTipo: *t, AmbitoID: *amb, AmbitoNombre: nom})
		}
	}
	if err := rows.Err(); err != nil {
		a.fallo(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (a *API) adminCuentaCrear(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Correo     string `json:"correo"`
		Nombre     string `json:"nombre"`
		Clave      string `json:"clave"`
		Rol        string `json:"rol"`
		AmbitoTipo string `json:"ambitoTipo"`
		AmbitoID   int64  `json:"ambitoId"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	in.Correo, in.Nombre = strings.TrimSpace(in.Correo), strings.TrimSpace(in.Nombre)
	if !strings.Contains(in.Correo, "@") || len(in.Correo) > 160 || in.Nombre == "" || len(in.Nombre) > 120 {
		httpx.Error(w, http.StatusUnprocessableEntity, "revisa el nombre y el correo")
		return
	}
	if len(in.Clave) < auth.MinClave {
		httpx.Error(w, http.StatusUnprocessableEntity, "la contraseña debe tener al menos 12 caracteres")
		return
	}
	// Desde aquí solo se crean cuentas de trabajo. El superadministrador se define al instalar el sistema.
	if in.Rol != "admin" && in.Rol != "editor" {
		httpx.Error(w, http.StatusUnprocessableEntity, "el rol debe ser administrador o editor")
		return
	}
	if in.AmbitoTipo != "escuela" && in.AmbitoTipo != "facultad" && in.AmbitoTipo != "universidad" {
		httpx.Error(w, http.StatusUnprocessableEntity, "elige dónde trabajará la cuenta")
		return
	}
	var existe bool
	q := map[string]string{"escuela": "escuela", "facultad": "facultad", "universidad": "universidad"}[in.AmbitoTipo]
	if err := a.Auth.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM `+q+` WHERE id=$1)`, in.AmbitoID).Scan(&existe); err != nil || !existe { // #nosec G202 -- q sale de una lista fija
		httpx.Error(w, http.StatusUnprocessableEntity, "ese lugar no existe")
		return
	}
	hash, err := auth.HashClave(in.Clave)
	if err != nil {
		a.fallo(w, err)
		return
	}
	tx, err := a.Auth.DB.Begin(r.Context())
	if err != nil {
		a.fallo(w, err)
		return
	}
	defer tx.Rollback(r.Context()) //nolint:errcheck
	var id int64
	if err := tx.QueryRow(r.Context(), `INSERT INTO usuario (correo, nombre, hash) VALUES ($1,$2,$3) RETURNING id`, in.Correo, in.Nombre, hash).Scan(&id); err != nil {
		a.fallo(w, err) // 23505 → «ya existe un registro con esos datos»
		return
	}
	if _, err := tx.Exec(r.Context(), `INSERT INTO rol_asignacion (usuario_id, rol, ambito_tipo, ambito_id) VALUES ($1,$2,$3,$4)`, id, in.Rol, in.AmbitoTipo, in.AmbitoID); err != nil {
		a.fallo(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		a.fallo(w, err)
		return
	}
	auditar(r, "cuenta creada", in.Correo, in.Rol, in.AmbitoTipo)
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (a *API) adminCuentaActualizar(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "identificador inválido")
		return
	}
	var in struct {
		Activo *bool   `json:"activo"`
		Clave  *string `json:"clave"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if id == usuarioDe(r).ID && in.Activo != nil && !*in.Activo {
		httpx.Error(w, http.StatusUnprocessableEntity, "no puedes desactivar tu propia cuenta")
		return
	}
	tx, err := a.Auth.DB.Begin(r.Context())
	if err != nil {
		a.fallo(w, err)
		return
	}
	defer tx.Rollback(r.Context()) //nolint:errcheck
	if in.Activo != nil {
		if tag, err := tx.Exec(r.Context(), `UPDATE usuario SET activo=$2, sesion_version=sesion_version+1 WHERE id=$1`, id, *in.Activo); err != nil || tag.RowsAffected() == 0 {
			if err == nil {
				err = pgx.ErrNoRows
			}
			a.fallo(w, err)
			return
		}
	}
	if in.Clave != nil {
		if len(*in.Clave) < auth.MinClave {
			httpx.Error(w, http.StatusUnprocessableEntity, "la contraseña debe tener al menos 12 caracteres")
			return
		}
		hash, err := auth.HashClave(*in.Clave)
		if err != nil {
			a.fallo(w, err)
			return
		}
		if _, err := tx.Exec(r.Context(), `UPDATE usuario SET hash=$2, sesion_version=sesion_version+1 WHERE id=$1`, id, hash); err != nil {
			a.fallo(w, err)
			return
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		a.fallo(w, err)
		return
	}
	a.Auth.Invalidar()
	auditar(r, "cuenta actualizada", strconv.FormatInt(id, 10))
	w.WriteHeader(http.StatusNoContent)
}

// origenDeSitio valida la dirección del sitio de una escuela y la reduce a su origen (https://dominio[:puerto]).
// Vacío = sin sitio registrado. http solo se admite para localhost (desarrollo).
func origenDeSitio(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", nil
	}
	u, err := url.Parse(v)
	host := ""
	if err == nil {
		host = u.Hostname()
	}
	local := host == "localhost" || host == "127.0.0.1"
	if err == nil && !reHostSitio.MatchString(u.Host) { // nada de «;», comillas ni otros signos: acaba en una cabecera CSP
		err = errors.New("dirección inválida")
	}
	if err != nil || host == "" || u.User != nil || (u.Scheme != "https" && !(u.Scheme == "http" && local)) || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("escribe solo la dirección del sitio, por ejemplo https://agroindustrial.unitru.edu.pe")
	}
	return u.Scheme + "://" + u.Host, nil
}
