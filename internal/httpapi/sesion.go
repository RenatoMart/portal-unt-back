package httpapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"portal-unt-back/internal/auth"
	"portal-unt-back/internal/platform/httpx"
)

// La sesión vive en una cookie HttpOnly: JavaScript no puede leerla (un XSS no puede robar el token) y el navegador
// la manda solo. Como las cookies viajan solas, las peticiones que modifican datos exigen además el token anti-CSRF
// en la cabecera X-CSRF-Token y que el Origin sea el propio panel.
const cookieSesion = "portal_sid"

type ctxKey struct{}
type ctxSesion struct{}

func usuarioDe(r *http.Request) *auth.Usuario {
	u, _ := r.Context().Value(ctxKey{}).(*auth.Usuario)
	return u
}

func sesionDe(r *http.Request) auth.Sesion {
	s, _ := r.Context().Value(ctxSesion{}).(auth.Sesion)
	return s
}

func (a *API) poner(w http.ResponseWriter, token string, exp time.Time) {
	http.SetCookie(w, &http.Cookie{ // #nosec G124 -- HttpOnly y SameSite=Strict fijos; Secure viene de COOKIE_SECURE (true por defecto)
		Name: cookieSesion, Value: token, Path: "/", Expires: exp, MaxAge: int(time.Until(exp).Seconds()),
		HttpOnly: true, Secure: a.Cfg.CookieSecure, SameSite: http.SameSiteStrictMode,
	})
}

func (a *API) borrar(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: cookieSesion, Value: "", Path: "/", MaxAge: -1, // #nosec G124 -- igual que arriba: es el borrado de la misma cookie
		Expires:  time.Unix(0, 0),
		HttpOnly: true, Secure: a.Cfg.CookieSecure, SameSite: http.SameSiteStrictMode})
}

// auditar deja constancia de eventos de seguridad (sin contraseñas ni tokens).
func auditar(r *http.Request, evento string, extra ...string) {
	log.Printf("seguridad: %s ip=%q %q" /* #nosec G706 -- %q escapa saltos de línea y comillas */, evento, httpx.IP(r), strings.Join(extra, " "))
}

// enmascarar deja el correo irreconocible para el registro: ab***@dominio.
func enmascarar(c string) string {
	c = strings.ToLower(strings.TrimSpace(c))
	i := strings.Index(c, "@")
	if i < 2 {
		return "***"
	}
	return c[:2] + "***" + c[i:]
}

// origenPropio comprueba que la petición viene de una página del mismo sitio (defensa CSRF adicional al token).
func origenPropio(r *http.Request) bool {
	if sf := r.Header.Get("Sec-Fetch-Site"); sf == "cross-site" {
		return false
	}
	o := r.Header.Get("Origin")
	if o == "" {
		return true // peticiones sin Origin (no navegador): las protege el token CSRF
	}
	u, err := url.Parse(o)
	return err == nil && u.Host != "" && u.Host == r.Host
}

func metodoSeguro(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	if !a.limLogin.Permitir(httpx.IP(r)) {
		auditar(r, "login bloqueado por IP")
		httpx.Error(w, http.StatusTooManyRequests, "demasiados intentos, espera unos minutos")
		return
	}
	if !origenPropio(r) {
		httpx.Error(w, http.StatusForbidden, "origen no permitido")
		return
	}
	var in struct {
		Correo string `json:"correo"`
		Clave  string `json:"clave"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "solicitud inválida")
		return
	}
	cuenta := strings.ToLower(strings.TrimSpace(in.Correo))
	if len(cuenta) > 254 || len(in.Clave) > 200 {
		httpx.Error(w, http.StatusUnauthorized, auth.ErrCredenciales.Error())
		return
	}
	// Freno por cuenta DESDE ESTA IP (5 intentos / 15 min): quien falla se frena a sí mismo, no al dueño de la
	// cuenta, que entra desde otra dirección. Y un tope global por cuenta, mucho más alto, contra la fuerza bruta
	// repartida entre muchas IP.
	claveIP := "ip:" + cuenta + "|" + httpx.IP(r)
	if !a.limCuenta.Permitir(claveIP) || !a.limCuentaGlobal.Permitir(cuenta) {
		auditar(r, "login bloqueado por cuenta", "cuenta="+enmascarar(cuenta))
		httpx.Error(w, http.StatusTooManyRequests, "demasiados intentos, espera unos minutos")
		return
	}
	u, err := a.Auth.Autenticar(r.Context(), in.Correo, in.Clave)
	if errors.Is(err, auth.ErrCredenciales) {
		auditar(r, "login fallido", "cuenta="+enmascarar(cuenta))
		httpx.Error(w, http.StatusUnauthorized, err.Error())
		return
	}
	if err != nil {
		a.fallo(w, err)
		return
	}
	a.limCuenta.Reiniciar(claveIP)
	ahora := time.Now()
	token, exp, err := a.Tokens.Emitir(u.ID, ahora)
	if err != nil {
		a.fallo(w, err)
		return
	}
	a.poner(w, token, exp)
	auditar(r, "login correcto", "usuario="+strconv.FormatInt(u.ID, 10))
	sesion := auth.Sesion{UsuarioID: u.ID, Inicio: time.Unix(ahora.Unix(), 0), Expira: exp}
	httpx.JSON(w, http.StatusOK, map[string]any{"usuario": u, "csrf": a.Tokens.CSRF(sesion), "expira": exp})
}

// logout borra la cookie y, además, anula en el servidor las sesiones abiertas de esa cuenta: un token copiado
// antes de salir deja de servir. La cookie es SameSite=Strict, así que otro sitio no puede provocar este cierre.
func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieSesion); err == nil && c.Value != "" && origenPropio(r) {
		if ses, err := a.Tokens.Verificar(c.Value); err == nil {
			if err := a.Auth.CerrarSesiones(r.Context(), ses.UsuarioID); err != nil {
				log.Printf("logout: no se pudo anular la sesión: %v", err)
			} else {
				auditar(r, "sesión cerrada", "usuario="+strconv.FormatInt(ses.UsuarioID, 10))
			}
		}
	}
	a.borrar(w)
	w.WriteHeader(http.StatusNoContent)
}

// me devuelve el usuario de la sesión y el token anti-CSRF que el panel guarda solo en memoria.
func (a *API) me(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, struct {
		*auth.Usuario
		CSRF string `json:"csrf"`
	}{usuarioDe(r), a.Tokens.CSRF(sesionDe(r))})
}

// autenticado: lee la cookie, valida firma/emisor/audiencia/vencimiento, comprueba que el usuario sigue activo y que
// la sesión no fue invalidada, exige CSRF + Origen en las peticiones que modifican datos, renueva la sesión mientras
// haya actividad y deja usuario y sesión en el contexto. Los GET se recuerdan 2 min (por usuario) y cualquier
// escritura exitosa vacía esa memoria.
func (a *API) autenticado(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieSesion)
		if err != nil || c.Value == "" {
			httpx.Error(w, http.StatusUnauthorized, "falta iniciar sesión")
			return
		}
		ses, err := a.Tokens.Verificar(c.Value)
		if err != nil {
			a.borrar(w)
			httpx.Error(w, http.StatusUnauthorized, auth.ErrToken.Error())
			return
		}
		u, err := a.Auth.PorID(r.Context(), ses.UsuarioID)
		if err != nil {
			if errors.Is(err, auth.ErrToken) {
				a.borrar(w)
				httpx.Error(w, http.StatusUnauthorized, err.Error())
			} else { // base de datos lenta o petición cancelada: no se cierra la sesión por eso
				a.fallo(w, err)
			}
			return
		}
		// Cambió la clave, el rol o se cerró la sesión después de iniciar esta. El inicio se guarda en segundos
		// enteros: una sesión del MISMO segundo que el corte también se descarta (si no, quedaría viva).
		if !ses.Inicio.After(u.TokenDesde.Truncate(time.Second)) {
			a.borrar(w)
			httpx.Error(w, http.StatusUnauthorized, auth.ErrToken.Error())
			return
		}
		if !metodoSeguro(r.Method) {
			if !origenPropio(r) || !a.Tokens.CSRFValido(ses, r.Header.Get("X-CSRF-Token")) {
				auditar(r, "CSRF rechazado", "usuario="+strconv.FormatInt(u.ID, 10), r.Method, r.URL.Path)
				httpx.Error(w, http.StatusForbidden, "petición no permitida")
				return
			}
		}
		// Renovación: si queda menos de la mitad de la vida del token, se emite uno nuevo (respetando el tope absoluto).
		if time.Until(ses.Expira) < a.Tokens.Inactividad/2 && time.Since(ses.Inicio) < a.Tokens.Maxima {
			if t, exp, err := a.Tokens.Emitir(ses.UsuarioID, ses.Inicio); err == nil {
				a.poner(w, t, exp)
			}
		}
		ctx := context.WithValue(context.WithValue(r.Context(), ctxKey{}, u), ctxSesion{}, ses)
		r = r.WithContext(ctx)

		if !metodoSeguro(r.Method) {
			sw := &capturador{ResponseWriter: w, status: http.StatusOK, soloEstado: true}
			h(sw, r)
			if sw.status < 400 {
				a.respuestas.Clear() // algo cambió: lo recordado ya no vale
			}
			return
		}
		clave := strconv.FormatInt(u.ID, 10) + "|" + r.URL.RequestURI()
		if r.Method == http.MethodGet {
			if cc, ok := a.respuestas.Get(clave); ok {
				cc.escribir(w, r)
				return
			}
		}
		cap := &capturador{ResponseWriter: w, status: http.StatusOK, buf: &bytes.Buffer{}, cab: http.Header{}}
		h(cap, r)
		if r.Method == http.MethodGet && cap.status == http.StatusOK && cap.buf.Len() < 2<<20 {
			cc := &respuestaCacheada{tipo: cap.cab.Get("Content-Type"), cuerpo: cap.buf.Bytes()}
			sum := sha256.Sum256(cc.cuerpo)
			cc.etag = `"` + hex.EncodeToString(sum[:8]) + `"`
			a.respuestas.Set(clave, cc, 2*time.Minute)
			cc.escribir(w, r)
			return
		}
		cap.volcar()
	}
}
