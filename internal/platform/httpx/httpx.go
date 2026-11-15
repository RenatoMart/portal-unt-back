package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type errorBody struct {
	Error struct {
		Mensaje string `json:"mensaje"`
	} `json:"error"`
}

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func Error(w http.ResponseWriter, status int, mensaje string) {
	var b errorBody
	b.Error.Mensaje = mensaje
	JSON(w, status, b)
}

var ErrCuerpo = errors.New("cuerpo JSON inválido")

// Decode lee el cuerpo JSON con tope de 2 MB. Es ESTRICTO: rechaza campos que el destino no declara
// (evita «mass assignment»: nadie puede colar role, isAdmin, escuelaId… en una petición) y datos sobrantes.
func Decode(r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 2<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return ErrCuerpo
	}
	if dec.More() { // un segundo valor JSON después del primero
		return ErrCuerpo
	}
	return nil
}

func PathInt(r *http.Request, nombre string) (int64, bool) {
	n, err := strconv.ParseInt(r.PathValue(nombre), 10, 64)
	return n, err == nil && n > 0
}

func QueryInt(r *http.Request, nombre string, defecto int) int {
	if n, err := strconv.Atoi(r.URL.Query().Get(nombre)); err == nil && n > 0 {
		return n
	}
	return defecto
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(c int) { s.status = c; s.ResponseWriter.WriteHeader(c) }

// Unwrap deja que http.ResponseController llegue al writer real (WebSocket necesita Hijack).
func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		log.Printf("%q %q %d %s" /* #nosec G706 -- %q escapa saltos de línea y comillas */, r.Method, r.URL.Path, sw.status, time.Since(t).Round(time.Millisecond))
	})
}

func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				Error(w, http.StatusInternalServerError, "error interno")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// CORS solo para la API PÚBLICA (el sitio de la escuela, otro origen). Lista blanca exacta, sin «*» y sin credenciales:
// el panel y su sesión por cookie son del mismo origen y nunca se exponen a otros sitios.
// CORS permite los orígenes fijos de la configuración y, además, los que acepte `dinamico` (p. ej. los dominios de las escuelas guardados en la base).
func CORS(origenes []string, dinamico ...func(string) bool) func(http.Handler) http.Handler {
	permitido := map[string]bool{}
	for _, o := range origenes {
		if o != "*" {
			permitido[o] = true
		}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			o := r.Header.Get("Origin")
			if o != "" && strings.HasPrefix(r.URL.Path, "/api/v1/public/") && (permitido[o] || dinamicoOK(dinamico, o)) {
				w.Header().Set("Access-Control-Allow-Origin", o)
				w.Header().Add("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, If-None-Match")
				w.Header().Set("Access-Control-Expose-Headers", "ETag")
				w.Header().Set("Access-Control-Max-Age", "600")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func dinamicoOK(fs []func(string) bool, o string) bool {
	for _, f := range fs {
		if f(o) {
			return true
		}
	}
	return false
}

// IP devuelve la IP del cliente (considera X-Forwarded-For del proxy).
// ConfiarProxy se activa solo si hay un proxy inverso de confianza delante (TRUST_PROXY=true).
// Si no, X-Forwarded-For lo puede escribir cualquiera y serviría para esquivar los límites por IP.
var ConfiarProxy bool

// CabeceraIP: si el proxy de confianza entrega la IP real del visitante en una cabecera propia (p. ej. X-Real-IP),
// se usa esa. Solo se lee con ConfiarProxy activo, y solo si contiene una IP válida.
var CabeceraIP string

// IP devuelve la IP del cliente. Con proxy de confianza toma la ÚLTIMA entrada de X-Forwarded-For
// (la que añadió nuestro proxy), nunca la primera (que el cliente controla).
func IP(r *http.Request) string {
	if ConfiarProxy && CabeceraIP != "" {
		if ip := net.ParseIP(strings.TrimSpace(r.Header.Get(CabeceraIP))); ip != nil {
			return ip.String()
		}
	}
	if ConfiarProxy {
		if f := r.Header.Get("X-Forwarded-For"); f != "" {
			partes := strings.Split(f, ",")
			if ip := strings.TrimSpace(partes[len(partes)-1]); ip != "" {
				return ip
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// Cabeceras de seguridad para todas las respuestas.
func Seguridad(hsts bool, framePermitido []string, dinamico ...func() []string) func(http.Handler) http.Handler {
	csp := func() string {
		lista := append([]string{}, framePermitido...)
		for _, d := range dinamico {
			lista = append(lista, d()...)
		}
		frame := "'none'"
		if len(lista) > 0 {
			frame = "'self' " + strings.Join(lista, " ")
		}
		// El panel es una SPA propia: scripts y estilos solo del mismo origen (los estilos en línea los usa React para
		// tamaños dinámicos), fuentes de Google, imágenes propias, y el sitio público dentro de la vista previa.
		return "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
			"font-src 'self' https://fonts.gstatic.com; img-src 'self' data: blob:; connect-src 'self'; " +
			"frame-src " + frame + "; frame-ancestors 'none'; base-uri 'none'; form-action 'self'; object-src 'none'"
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
			h.Set("Cross-Origin-Opener-Policy", "same-origin")
			if !strings.HasPrefix(r.URL.Path, "/media/") && !strings.HasPrefix(r.URL.Path, "/api/v1/public/") {
				h.Set("X-Frame-Options", "DENY")
				h.Set("Content-Security-Policy", csp())
			}
			if hsts {
				h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Timeout limita lo que puede tardar cada petición (la base remota a veces se cuelga): pasado el
// plazo las consultas se cancelan y el cliente recibe un error claro en vez de esperar minutos.
func Timeout(d time.Duration, omitir func(*http.Request) bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if omitir != nil && omitir(r) {
				next.ServeHTTP(w, r)
				return
			}
			ctx, cancelar := context.WithTimeout(r.Context(), d)
			defer cancelar()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
