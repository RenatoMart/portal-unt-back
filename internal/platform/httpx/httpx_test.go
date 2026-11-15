package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestIPNoConfiaEnXForwardedFor(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "203.0.113.9:5555"
	r.Header.Set("X-Forwarded-For", "1.2.3.4")
	ConfiarProxy = false
	if got := IP(r); got != "203.0.113.9" {
		t.Fatalf("sin proxy de confianza se debe usar RemoteAddr, salió %q", got)
	}
	ConfiarProxy = true
	defer func() { ConfiarProxy = false }()
	r.Header.Set("X-Forwarded-For", "6.6.6.6, 198.51.100.7")
	if got := IP(r); got != "198.51.100.7" {
		t.Fatalf("con proxy de confianza se toma la última entrada (la del proxy), salió %q", got)
	}
}

func TestDecodeEstricto(t *testing.T) {
	type dto struct {
		Nombre string `json:"nombre"`
	}
	casos := map[string]struct {
		cuerpo string
		ok     bool
	}{
		"válido":             {`{"nombre":"a"}`, true},
		"campo extra (role)": {`{"nombre":"a","role":"admin"}`, false},
		"dos objetos":        {`{"nombre":"a"}{"nombre":"b"}`, false},
		"no es JSON":         {`hola`, false},
	}
	for n, c := range casos {
		r := httptest.NewRequest("POST", "/", strings.NewReader(c.cuerpo))
		var d dto
		if err := Decode(r, &d); (err == nil) != c.ok {
			t.Errorf("%s: ok=%v err=%v", n, c.ok, err)
		}
	}
	grande := httptest.NewRequest("POST", "/", strings.NewReader(`{"nombre":"`+strings.Repeat("a", 3<<20)+`"}`))
	var d dto
	if Decode(grande, &d) == nil {
		t.Error("un cuerpo de más de 2 MB debe rechazarse")
	}
}

func TestCORSListaBlancaSinComodin(t *testing.T) {
	h := CORS([]string{"https://sitio.unitru.edu.pe", "*"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	pedir := func(origen, ruta string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", ruta, nil)
		r.Header.Set("Origin", origen)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if pedir("https://sitio.unitru.edu.pe", "/api/v1/public/x").Header().Get("Access-Control-Allow-Origin") == "" {
		t.Error("el origen de la lista blanca debe permitirse en la API pública")
	}
	if pedir("https://malo.example", "/api/v1/public/x").Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("un origen ajeno no debe permitirse")
	}
	if pedir("https://sitio.unitru.edu.pe", "/api/v1/panel/me").Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("la API del panel NUNCA se abre a otros orígenes")
	}
	if pedir("https://sitio.unitru.edu.pe", "/api/v1/public/x").Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Error("no se permiten credenciales entre orígenes")
	}
}

func TestLimitadorTopeDeClaves(t *testing.T) {
	l := NuevoLimitador(1, time.Hour)
	for i := 0; i < 25000; i++ {
		l.Permitir(strings.Repeat("a", 1) + string(rune(i)) + "k")
	}
	if len(l.hits) > 20001 {
		t.Fatalf("el limitador no puede crecer sin límite: %d claves", len(l.hits))
	}
}

func TestSeguridadCabeceras(t *testing.T) {
	h := Seguridad(true, []string{"https://sitio.unitru.edu.pe"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/panel/", nil))
	for _, k := range []string{"X-Content-Type-Options", "X-Frame-Options", "Content-Security-Policy", "Strict-Transport-Security", "Referrer-Policy"} {
		if w.Header().Get(k) == "" {
			t.Errorf("falta la cabecera %s", k)
		}
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Error("el panel no debe poder incrustarse en otros sitios")
	}
}

func TestIPCabeceraPropiaDelProxy(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.1:5555"
	r.Header.Set("X-Forwarded-For", "6.6.6.6, 10.0.0.2")
	r.Header.Set("X-Real-IP", "198.51.100.7")
	CabeceraIP = "X-Real-IP"
	defer func() { ConfiarProxy, CabeceraIP = false, "" }()
	ConfiarProxy = false
	if got := IP(r); got != "10.0.0.1" {
		t.Fatalf("sin proxy de confianza la cabecera se ignora, salió %q", got)
	}
	ConfiarProxy = true
	if got := IP(r); got != "198.51.100.7" {
		t.Fatalf("con proxy de confianza se usa la cabecera indicada, salió %q", got)
	}
	r.Header.Set("X-Real-IP", "no-es-una-ip")
	if got := IP(r); got != "10.0.0.2" {
		t.Fatalf("una cabecera sin IP válida se descarta, salió %q", got)
	}
}
