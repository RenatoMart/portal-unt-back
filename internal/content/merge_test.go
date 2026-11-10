package content

import (
	"encoding/json"
	"reflect"
	"testing"
)

func fusion(t *testing.T, base, sobre string) any {
	t.Helper()
	var b, s any
	if err := json.Unmarshal([]byte(base), &b); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(sobre), &s); err != nil {
		t.Fatal(err)
	}
	return FusionProfunda(b, s)
}

func TestFusionProfunda(t *testing.T) {
	casos := []struct {
		nombre, base, sobre, esperado string
	}{
		{"objetos se mezclan campo a campo", `{"a":{"x":1,"y":2},"b":1}`, `{"a":{"y":9,"z":3}}`, `{"a":{"x":1,"y":9,"z":3},"b":1}`},
		{"la lista de la escuela reemplaza a la de la universidad", `{"l":[1,2,3]}`, `{"l":[4]}`, `{"l":[4]}`},
		{"un escalar reemplaza", `{"n":"a"}`, `{"n":"b"}`, `{"n":"b"}`},
		{"campo ausente en la escuela se hereda", `{"n":"a","m":"b"}`, `{}`, `{"n":"a","m":"b"}`},
		{"lista vacía explícita vacía la herencia", `{"l":[1]}`, `{"l":[]}`, `{"l":[]}`},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var esperado any
			_ = json.Unmarshal([]byte(c.esperado), &esperado)
			if got := fusion(t, c.base, c.sobre); !reflect.DeepEqual(got, esperado) {
				t.Fatalf("obtuve %v, esperaba %v", got, esperado)
			}
		})
	}
}

func TestFusionNoModificaLaBase(t *testing.T) {
	base := map[string]any{"a": map[string]any{"x": 1.0}}
	FusionProfunda(base, map[string]any{"a": map[string]any{"x": 2.0}})
	if base["a"].(map[string]any)["x"] != 1.0 {
		t.Fatal("la fusión no debe mutar el valor base")
	}
}

func TestRegistryCargaEsquemas(t *testing.T) {
	r, err := NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	if n := len(r.Lista()); n != 17 {
		t.Fatalf("se esperaban 17 esquemas, hay %d", n)
	}
	if err := r.Validar("seo", []byte(`{"title":"x","description":"y","lang":"es"}`)); err != nil {
		t.Fatalf("seo válido rechazado: %v", err)
	}
	if err := r.Validar("seo", []byte(`{"title":5}`)); err == nil {
		t.Fatal("seo con título numérico debió rechazarse")
	}
	if err := r.Validar("no-existe", []byte(`{}`)); err != ErrClaveDesconocida {
		t.Fatalf("esperaba ErrClaveDesconocida, obtuve %v", err)
	}
}
