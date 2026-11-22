package validar

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestURL(t *testing.T) {
	ok := []string{"", "/media/1.png", "https://unitru.edu.pe/x", "HTTP://a.b"}
	mal := []string{"javascript:alert(1)", " JaVa\tScript:alert(1)", "data:text/html,<script>", "//evil.com/x", "ftp://x", "vbscript:x", "/a\\b", "mailto:a@b.c"}
	for _, u := range ok {
		if err := URL("u", u, false); err != nil {
			t.Errorf("%q rechazada: %v", u, err)
		}
	}
	for _, u := range mal {
		if err := URL("u", u, false); err == nil {
			t.Errorf("%q aceptada", u)
		}
	}
	if err := URL("u", "mailto:a@b.c", true); err != nil {
		t.Error(err)
	}
}

func decodificar(s string) any {
	var v any
	_ = json.Unmarshal([]byte(s), &v)
	return v
}

func TestContenido(t *testing.T) {
	if err := Contenido(decodificar(`{"items":[{"link":"javascript:alert(1)"}]}`)); err == nil {
		t.Error("javascript: aceptado en link")
	}
	if err := Contenido(decodificar(`{"foto":"data:text/html,x"}`)); err == nil {
		t.Error("data: aceptado en foto")
	}
	if err := Contenido(decodificar(`{"texto":"Data: 2026, sede central"}`)); err != nil {
		t.Errorf("texto normal rechazado: %v", err)
	}
	if err := Contenido(decodificar(`{"title":"` + strings.Repeat("a", MaxTextoContenido+1) + `"}`)); err == nil {
		t.Error("texto largo aceptado")
	}
	if err := Contenido(decodificar(`{"bolsaTrabajo":"Bolsa de trabajo","x":{"enlace":"//evil.com"}}`)); err == nil {
		t.Error("//evil.com aceptado")
	}
	if err := Contenido(decodificar(`{"bolsaTrabajo":"Bolsa de trabajo"}`)); err != nil {
		t.Errorf("etiqueta rechazada: %v", err)
	}
	if err := Contenido(decodificar(`{"escuela":"/media/3.png","correo":"a@b.c","web":"https://x.pe"}`)); err != nil {
		t.Errorf("válido rechazado: %v", err)
	}
}
