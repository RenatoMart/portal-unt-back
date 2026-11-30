package httpapi

import (
	"bytes"
	"context"
	"errors"
	"log"
	"net/http"
	"portal-unt-back/internal/platform/memo"
	"strings"
	"time"

	"portal-unt-back/internal/auth"
	"portal-unt-back/internal/concurrencia"
	"portal-unt-back/internal/config"
	"portal-unt-back/internal/contacto"
	"portal-unt-back/internal/content"
	"portal-unt-back/internal/docentes"
	"portal-unt-back/internal/media"
	"portal-unt-back/internal/noticias"
	"portal-unt-back/internal/perfil"
	"portal-unt-back/internal/plan"
	"portal-unt-back/internal/platform/httpx"
	"portal-unt-back/internal/realtime"
	"portal-unt-back/internal/tenant"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type API struct {
	Cfg      config.Config
	DB       *pgxpool.Pool
	Tenant   *tenant.Store
	Content  *content.Service
	Perfil   *perfil.Builder
	Docentes *docentes.Store
	Noticias *noticias.Store
	Plan     *plan.Store
	Media    *media.Store
	Contacto *contacto.Store
	Auth     *auth.Store
	Tokens   auth.Tokens
	Hub      *realtime.Hub

	respuestas *memo.Cache[string, *respuestaCacheada]

	limContacto *httpx.Limitador
	limLogin    *httpx.Limitador
	limCuenta   *httpx.Limitador // intentos por cuenta desde una misma IP
	// tope por cuenta sumando todas las IP: alto, para que un tercero no pueda bloquear a su dueño con pocos intentos
	limCuentaGlobal *httpx.Limitador

	publicas *memo.Cache[string, []byte] // respuestas públicas de noticias ya serializadas
}

func New(a API) *API {
	a.limContacto = httpx.NuevoLimitador(5, 10*time.Minute)
	a.limLogin = httpx.NuevoLimitador(10, 5*time.Minute)
	a.limCuenta = httpx.NuevoLimitador(5, 15*time.Minute)
	a.limCuentaGlobal = httpx.NuevoLimitador(60, time.Hour)
	a.publicas = &memo.Cache[string, []byte]{Max: 500}
	a.respuestas = &memo.Cache[string, *respuestaCacheada]{Max: 600}
	a.Hub = realtime.NewHub()
	a.Hub.Origenes = hostsPermitidos(a.Cfg.CORSOrigins)
	a.Hub.Autorizar = a.puedeSala
	return &a
}

// Routes registra todas las rutas con el ServeMux de la biblioteca estándar.
func (a *API) Routes() http.Handler {
	m := http.NewServeMux()

	m.HandleFunc("GET /health", a.health)
	m.Handle("GET /media/", a.Media.Handler())
	m.Handle("GET /panel/", panelWeb())
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/panel/", http.StatusFound) })

	// ---- Público ----
	const pub = "/api/v1/public/escuelas/{slug}"
	m.HandleFunc("GET "+pub+"/perfil", a.perfilPublico)
	m.HandleFunc("GET "+pub+"/noticias", a.noticiasPublicas)
	m.HandleFunc("GET "+pub+"/noticias/{id}", a.noticiaPublica)
	m.HandleFunc("POST "+pub+"/consultas", a.crearConsulta)

	// ---- Panel ----
	const pan = "/api/v1/panel"
	m.HandleFunc("POST "+pan+"/auth/login", a.login)
	m.HandleFunc("POST "+pan+"/auth/logout", a.logout)
	m.HandleFunc("GET "+pan+"/me", a.autenticado(a.me))
	m.HandleFunc("GET "+pan+"/arbol", a.autenticado(a.arbol))

	// Administración general: solo el superadministrador.
	const adm = pan + "/admin"
	m.HandleFunc("GET "+adm+"/escuelas", a.soloSuperadmin(a.adminEscuelas))
	m.HandleFunc("POST "+adm+"/escuelas", a.soloSuperadmin(a.adminEscuelaCrear))
	m.HandleFunc("PUT "+adm+"/escuelas/{id}", a.soloSuperadmin(a.adminEscuelaActualizar))
	m.HandleFunc("POST "+adm+"/facultades", a.soloSuperadmin(a.adminFacultadCrear))
	m.HandleFunc("GET "+adm+"/cuentas", a.soloSuperadmin(a.adminCuentas))
	m.HandleFunc("POST "+adm+"/cuentas", a.soloSuperadmin(a.adminCuentaCrear))
	m.HandleFunc("PUT "+adm+"/cuentas/{id}", a.soloSuperadmin(a.adminCuentaActualizar))

	m.HandleFunc("GET "+pan+"/contenido/esquemas", a.autenticado(a.esquemas))
	const amb = pan + "/ambitos/{tipo}/{id}"
	m.HandleFunc("GET "+amb+"/contenido", a.autenticado(a.contenidoListar))
	m.HandleFunc("POST "+pan+"/ws-ticket", a.autenticado(a.wsTicket))
	m.Handle("GET "+pan+"/ws", a.Hub.Handler())
	m.HandleFunc("GET "+amb+"/contenido/{clave}", a.autenticado(a.contenidoGet))
	m.HandleFunc("PUT "+amb+"/contenido/{clave}", a.autenticado(a.contenidoPut))
	m.HandleFunc("GET "+amb+"/contenido/{clave}/versiones", a.autenticado(a.contenidoVersiones))
	m.HandleFunc("POST "+amb+"/contenido/{clave}/revertir", a.autenticado(a.contenidoRevertir))
	m.HandleFunc("GET "+amb+"/media", a.autenticado(a.mediaListar))
	m.HandleFunc("POST "+amb+"/media", a.autenticado(a.mediaSubir))
	m.HandleFunc("DELETE "+pan+"/media/{id}", a.autenticado(a.mediaEliminar))

	const esc = pan + "/escuelas/{id}"
	m.HandleFunc("GET "+esc+"/contenido/{clave}/capas", a.autenticado(a.contenidoCapas))
	m.HandleFunc("GET "+esc+"/docentes", a.autenticado(a.docentesListar))
	m.HandleFunc("POST "+esc+"/docentes", a.autenticado(a.docentesCrear))
	m.HandleFunc("GET "+pan+"/docentes/{id}", a.autenticado(a.docenteGet))
	m.HandleFunc("PUT "+pan+"/docentes/{id}", a.autenticado(a.docenteActualizar))
	m.HandleFunc("DELETE "+pan+"/docentes/{id}", a.autenticado(a.docenteEliminar))

	m.HandleFunc("GET "+esc+"/noticias", a.autenticado(a.noticiasListar))
	m.HandleFunc("POST "+esc+"/noticias", a.autenticado(a.noticiasCrear))
	m.HandleFunc("GET "+pan+"/noticias/{id}", a.autenticado(a.noticiaGet))
	m.HandleFunc("PUT "+pan+"/noticias/{id}", a.autenticado(a.noticiaActualizar))
	m.HandleFunc("DELETE "+pan+"/noticias/{id}", a.autenticado(a.noticiaEliminar))

	m.HandleFunc("GET "+esc+"/planes", a.autenticado(a.planesListar))
	m.HandleFunc("POST "+esc+"/planes", a.autenticado(a.planesCrear))
	m.HandleFunc("GET "+pan+"/planes/{id}", a.autenticado(a.planGet))
	m.HandleFunc("PUT "+pan+"/planes/{id}", a.autenticado(a.planActualizar))
	m.HandleFunc("DELETE "+pan+"/planes/{id}", a.autenticado(a.planEliminar))
	m.HandleFunc("POST "+pan+"/planes/{id}/vigente", a.autenticado(a.planVigente))
	m.HandleFunc("GET "+pan+"/planes/{id}/cursos", a.autenticado(a.cursosListar))
	m.HandleFunc("POST "+pan+"/planes/{id}/cursos", a.autenticado(a.cursosCrear))
	m.HandleFunc("POST "+pan+"/planes/{id}/importar", a.autenticado(a.cursosImportar))
	m.HandleFunc("PUT "+pan+"/cursos/{id}", a.autenticado(a.cursoActualizar))
	m.HandleFunc("DELETE "+pan+"/cursos/{id}", a.autenticado(a.cursoEliminar))
	m.HandleFunc("PUT "+pan+"/cursos/{id}/prerrequisitos", a.autenticado(a.cursoPrerrequisitos))

	m.HandleFunc("GET "+esc+"/consultas", a.autenticado(a.consultasListar))
	m.HandleFunc("PUT "+pan+"/consultas/{id}", a.autenticado(a.consultaActualizar))

	m.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		httpx.Error(w, http.StatusNotFound, "ruta no encontrada")
	})

	var h http.Handler = m
	h = httpx.CORS(a.Cfg.CORSOrigins, a.Tenant.DominioPermitido)(h)
	h = httpx.Seguridad(a.Cfg.HSTS, a.Cfg.OrigenesSitio, a.Tenant.Dominios)(h)
	h = httpx.Timeout(25*time.Second, func(r *http.Request) bool {
		return (r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/media")) || r.Header.Get("Upgrade") != ""
	})(h)
	h = httpx.Gzip(h)
	h = httpx.Recoverer(h)
	return httpx.Logger(h)
}

// ---- Autenticación ----

// permitir comprueba que el usuario puede editar el ámbito; responde 404/403 si no.
func (a *API) permitir(w http.ResponseWriter, r *http.Request, amb tenant.Ambito) bool {
	cadena, err := a.Tenant.Cadena(r.Context(), amb)
	if err != nil {
		a.fallo(w, err)
		return false
	}
	if !usuarioDe(r).Puede(cadena) {
		httpx.Error(w, http.StatusForbidden, "no tienes permiso sobre este ámbito")
		return false
	}
	return true
}

func (a *API) permitirEscuela(w http.ResponseWriter, r *http.Request, id int64) bool {
	return a.permitir(w, r, tenant.Ambito{Tipo: tenant.Escuela, ID: id})
}

// ambitoDePath lee {tipo} e {id} de la ruta.
func ambitoDePath(w http.ResponseWriter, r *http.Request) (tenant.Ambito, bool) {
	tipo := r.PathValue("tipo")
	id, ok := httpx.PathInt(r, "id")
	if !tenant.TipoValido(tipo) || !ok {
		httpx.Error(w, http.StatusBadRequest, "ámbito inválido")
		return tenant.Ambito{}, false
	}
	return tenant.Ambito{Tipo: tipo, ID: id}, true
}

// fallo traduce errores de dominio y de base de datos a respuestas HTTP.
func (a *API) fallo(w http.ResponseWriter, err error) {
	var pg *pgconn.PgError
	var conf *concurrencia.Conflicto
	switch {
	case errors.As(err, &conf):
		httpx.JSON(w, http.StatusConflict, map[string]any{
			"error":   map[string]string{"mensaje": conf.Error(), "codigo": "conflicto"},
			"version": conf.Version, "actual": conf.Actual, "por": conf.Por,
		})
	case errors.Is(err, tenant.ErrNoEncontrado), errors.Is(err, content.ErrClaveDesconocida), errors.Is(err, content.ErrSinVersion):
		httpx.Error(w, http.StatusNotFound, "no encontrado")
	case errors.Is(err, plan.ErrCiclo), errors.Is(err, plan.ErrInvalido), errors.Is(err, content.ErrEsquema):
		httpx.Error(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, media.ErrTamano):
		httpx.Error(w, http.StatusRequestEntityTooLarge, err.Error())
	case errors.Is(err, media.ErrVacio), errors.Is(err, media.ErrContenido):
		httpx.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, media.ErrTipo), errors.Is(err, media.ErrPDFActivo):
		httpx.Error(w, http.StatusUnsupportedMediaType, err.Error())
	case errors.As(err, &pg) && pg.Code == "23505":
		httpx.Error(w, http.StatusConflict, "ya existe un registro con esos datos")
	case errors.As(err, &pg) && (pg.Code == "23514" || pg.Code == "23503" || pg.Code == "22P02"):
		httpx.Error(w, http.StatusUnprocessableEntity, "los datos no cumplen las reglas de la base")
	case errors.Is(err, context.Canceled):
		w.WriteHeader(499) // el cliente cerró la petición; nadie espera respuesta
	case errors.Is(err, context.DeadlineExceeded):
		httpx.Error(w, http.StatusServiceUnavailable, "la base de datos tardó demasiado; intenta de nuevo")
	default:
		log.Printf("error interno: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "error interno")
	}
}

// invalidar descarta todos los perfiles públicos (cambios de jerarquía).
func (a *API) invalidar() {
	a.Perfil.Invalidar()
	a.publicas.Clear()
}

// invalidarAmbito descarta solo los perfiles que dependen de ese ámbito (una escuela, las escuelas de una
// facultad o todas si es la universidad). La caché de noticias públicas es pequeña y se vacía entera.
func (a *API) invalidarAmbito(amb tenant.Ambito) {
	a.Perfil.InvalidarAmbito(amb)
	a.publicas.Clear()
}

func (a *API) invalidarEscuela(id int64) {
	a.invalidarAmbito(tenant.Ambito{Tipo: tenant.Escuela, ID: id})
}

// respuestaCacheada es una respuesta GET del panel guardada en memoria.
type respuestaCacheada struct {
	tipo   string
	cuerpo []byte
	etag   string
}

func (c *respuestaCacheada) escribir(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", c.tipo)
	w.Header().Set("ETag", c.etag)
	w.Header().Set("Cache-Control", "private, no-cache")
	if r.Header.Get("If-None-Match") == c.etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	_, _ = w.Write(c.cuerpo)
}

// capturador observa lo que escribe un handler: el estado siempre y, si se pide, también el cuerpo.
type capturador struct {
	http.ResponseWriter
	status     int
	soloEstado bool
	buf        *bytes.Buffer
	cab        http.Header
	cabEscrita bool
}

func (c *capturador) Header() http.Header {
	if c.soloEstado {
		return c.ResponseWriter.Header()
	}
	return c.cab
}
func (c *capturador) WriteHeader(s int) {
	c.status = s
	if c.soloEstado {
		c.ResponseWriter.WriteHeader(s)
	}
}
func (c *capturador) Write(b []byte) (int, error) {
	if c.soloEstado {
		return c.ResponseWriter.Write(b)
	}
	return c.buf.Write(b)
}
func (c *capturador) Unwrap() http.ResponseWriter { return c.ResponseWriter }

// volcar entrega al cliente lo capturado (respuestas que no se guardan, p. ej. errores).
func (c *capturador) volcar() {
	for k, v := range c.cab {
		c.ResponseWriter.Header()[k] = v
	}
	c.ResponseWriter.WriteHeader(c.status)
	_, _ = c.ResponseWriter.Write(c.buf.Bytes())
}
