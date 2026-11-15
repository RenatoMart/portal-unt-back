package httpapi

import "testing"

func TestOrigenDeSitio(t *testing.T) {
	validos := map[string]string{
		"":                                   "",
		"https://informatica.unitru.edu.pe":  "https://informatica.unitru.edu.pe",
		"https://informatica.unitru.edu.pe/": "https://informatica.unitru.edu.pe",
		" https://sitio-1.vercel.app ":       "https://sitio-1.vercel.app",
		"http://localhost:5173":              "http://localhost:5173",
	}
	for entrada, esperado := range validos {
		if got, err := origenDeSitio(entrada); err != nil || got != esperado {
			t.Errorf("origenDeSitio(%q) = %q, %v; se esperaba %q", entrada, got, err, esperado)
		}
	}
	invalidos := []string{
		"http://informatica.unitru.edu.pe", // http solo en localhost
		"https://a.com;sandbox",            // inyectaría una directiva en la cabecera CSP
		"https://a.com'unsafe-inline'",
		"https://usuario@a.com",
		"https://a.com/ruta",
		"https://a.com?x=1",
		"javascript:alert(1)",
		"https://*.vercel.app",
	}
	for _, entrada := range invalidos {
		if got, err := origenDeSitio(entrada); err == nil {
			t.Errorf("origenDeSitio(%q) debía rechazarse, devolvió %q", entrada, got)
		}
	}
}
