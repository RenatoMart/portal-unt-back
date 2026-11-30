package perfil

import (
	"bytes"
	"compress/gzip"
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"portal-unt-back/internal/tenant"
)

// paquete arma un perfil mínimo de prueba para una escuela (con los ids que usa la invalidación).
func paquete(t *testing.T, uni, fac, esc int64) *Paquete {
	t.Helper()
	cuerpo := []byte(`{"escuela":{"id":` + itoa(esc) + `,"facultadId":` + itoa(fac) + `,"universidadId":` + itoa(uni) + `},"x":1}`)
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(cuerpo); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return &Paquete{Cuerpo: cuerpo, Gzip: buf.Bytes(), ETag: etag(cuerpo)}
}

func itoa(n int64) string { return string(rune('0' + n)) } // ids de un dígito bastan para las pruebas

// conEscuelas deja en memoria (y en disco) tres escuelas: a y b en la facultad 10, c en la facultad 20.
func conEscuelas(t *testing.T) *Builder {
	t.Helper()
	b := &Builder{Dir: t.TempDir(), cache: map[string]*entrada{}}
	for slug, ids := range map[string][3]int64{"a": {1, 1, 1}, "b": {1, 1, 2}, "c": {1, 2, 3}} {
		p := paquete(t, ids[0], ids[1], ids[2])
		b.cache[slug] = &entrada{p: p, uni: ids[0], fac: ids[1], esc: ids[2]}
		b.guardarCopia(slug, p)
	}
	return b
}

func hayCopia(b *Builder, slug string) bool {
	_, err := os.Stat(b.rutaCopia(slug))
	return err == nil
}

func TestInvalidarSoloLaEscuelaQueCambio(t *testing.T) {
	b := conEscuelas(t)
	b.InvalidarAmbito(tenant.Ambito{Tipo: tenant.Escuela, ID: 2})
	if _, ok := b.cache["b"]; ok || hayCopia(b, "b") {
		t.Fatal("la escuela que cambió debía salir de memoria y de disco")
	}
	for _, s := range []string{"a", "c"} {
		if _, ok := b.cache[s]; !ok || !hayCopia(b, s) {
			t.Fatalf("la escuela %s no cambió y no debía invalidarse", s)
		}
	}
}

func TestInvalidarFacultadAfectaSoloASusEscuelas(t *testing.T) {
	b := conEscuelas(t)
	b.InvalidarAmbito(tenant.Ambito{Tipo: tenant.Facultad, ID: 1})
	if len(b.cache) != 1 || b.cache["c"] == nil {
		t.Fatalf("solo debía quedar la escuela c, quedan %v", len(b.cache))
	}
}

func TestInvalidarUniversidadAfectaATodas(t *testing.T) {
	b := conEscuelas(t)
	b.InvalidarAmbito(tenant.Ambito{Tipo: tenant.Universidad, ID: 1})
	if len(b.cache) != 0 {
		t.Fatal("un cambio de la universidad debía invalidar todas las escuelas")
	}
	for _, s := range []string{"a", "b", "c"} {
		if hayCopia(b, s) {
			t.Fatalf("quedó la copia en disco de %s", s)
		}
	}
}

func TestCopiasSeCarganComoViejasYSeSirvenAlInstante(t *testing.T) {
	orig := conEscuelas(t)
	b := &Builder{Dir: orig.Dir}
	n, err := b.CargarCopias()
	if err != nil || n != 3 {
		t.Fatalf("cargó %d copias, err %v", n, err)
	}
	e := b.cache["b"]
	if e == nil || !e.vieja || e.esc != 2 || e.fac != 1 || e.uni != 1 {
		t.Fatalf("copia mal cargada: %+v", e)
	}
	if e.p.ETag != orig.cache["b"].p.ETag || !bytes.Equal(e.p.Cuerpo, orig.cache["b"].p.Cuerpo) {
		t.Fatal("la copia debía tener el mismo cuerpo y ETag que el original")
	}
	// Se sirve sin tocar la base (el Builder no tiene base: si intentara armarla, fallaría).
	e.intento = time.Now() // evita el rearmado por detrás en la prueba
	p, err := b.Obtener(context.Background(), "b")
	if err != nil || p != e.p {
		t.Fatalf("debía devolver la copia al instante: %v", err)
	}
}

func TestCopiaDanadaSeDescarta(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "rota"+extCopia)
	if err := os.WriteFile(ruta, []byte("no es gzip"), 0o600); err != nil {
		t.Fatal(err)
	}
	b := &Builder{Dir: dir}
	if n, _ := b.CargarCopias(); n != 0 {
		t.Fatal("una copia dañada no debía cargarse")
	}
	if _, err := os.Stat(ruta); !os.IsNotExist(err) {
		t.Fatal("la copia dañada debía borrarse")
	}
}

func TestSlugInseguroNoTocaElDisco(t *testing.T) {
	b := &Builder{Dir: t.TempDir()}
	for _, s := range []string{"../x", "a/b", ".oculto", "", "MAYUS"} {
		if b.rutaCopia(s) != "" {
			t.Errorf("%q no debía convertirse en ruta", s)
		}
	}
}

func TestPrecalentarRespetaElLimiteDeParalelismo(t *testing.T) {
	var activos, maximo atomic.Int32
	b := &Builder{}
	// Simula el trabajo de armar cada escuela con singleflight, como hace trabajo().
	slugs := []string{"e1", "e2", "e3", "e4", "e5", "e6", "e7", "e8", "e9", "e10"}
	armar := func(context.Context, string) func() (any, error) {
		return func() (any, error) {
			n := activos.Add(1)
			for {
				m := maximo.Load()
				if n <= m || maximo.CompareAndSwap(m, n) {
					break
				}
			}
			time.Sleep(20 * time.Millisecond)
			activos.Add(-1)
			return &Paquete{}, nil
		}
	}
	b.precalentar(context.Background(), slugs, 3, armar)
	if maximo.Load() > 3 || maximo.Load() < 2 {
		t.Fatalf("se armaron %d a la vez; se esperaban hasta 3", maximo.Load())
	}
}
