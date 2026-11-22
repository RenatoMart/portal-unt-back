// Package validar reúne las comprobaciones de entrada compartidas por el panel: largo de los textos y
// direcciones (URL) seguras. Se aplican en el servidor, aunque el panel ya las muestre: una cuenta robada
// o un cliente a mano no pasa por la pantalla.
package validar

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Topes del contenido libre (en caracteres, no en bytes).
const (
	MaxTextoContenido = 10000 // cualquier texto de una sección de contenido
	MaxElementosLista = 2000  // elementos de una lista de una sección
	MaxEnlace         = 500
)

var ErrURL = errors.New("dirección no permitida: use una ruta /media/…, o una dirección http:// o https://")

// Largo comprueba que el texto no pase de max caracteres.
func Largo(campo, valor string, max int) error {
	if utf8.RuneCountInString(valor) > max {
		return fmt.Errorf("«%s» supera los %d caracteres", campo, max)
	}
	return nil
}

func limpio(v string) string {
	return strings.ToLower(strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return -1
		}
		return r
	}, v))
}

// Peligrosa dice si el texto empieza con un esquema que ejecuta código (javascript:, vbscript:, data:…).
// Se ignoran espacios y caracteres de control, con los que se suele esconder («java\tscript:»).
func Peligrosa(v string) bool {
	l := limpio(v)
	return strings.HasPrefix(l, "javascript:") || strings.HasPrefix(l, "vbscript:") || strings.HasPrefix(l, "data:")
}

// URL acepta vacío, una ruta propia («/media/…», nunca «//otro-sitio») o http(s)://.
// Con permitirContacto también admite mailto:, tel: y anclas (#).
func URL(campo, v string, permitirContacto bool) error {
	if v == "" {
		return nil
	}
	if err := Largo(campo, v, MaxEnlace); err != nil {
		return err
	}
	if Peligrosa(v) || strings.ContainsAny(v, "\\\r\n\t") {
		return fmt.Errorf("«%s»: %w", campo, ErrURL)
	}
	l := strings.ToLower(v)
	switch {
	case strings.HasPrefix(v, "/") && !strings.HasPrefix(v, "//"):
	case strings.HasPrefix(l, "https://"), strings.HasPrefix(l, "http://"):
	case permitirContacto && (strings.HasPrefix(l, "mailto:") || strings.HasPrefix(l, "tel:") || strings.HasPrefix(v, "#")):
	default:
		return fmt.Errorf("«%s»: %w", campo, ErrURL)
	}
	return nil
}

// camposURL: nombres de campo (en minúsculas, por trozos) que guardan una dirección.
var camposURL = []string{"url", "link", "enlace", "href", "foto", "imagen", "src", "pdf", "logo", "favicon", "portal", "bolsa", "libro"}

func esCampoURL(clave string) bool {
	k := strings.ToLower(clave)
	for _, c := range camposURL {
		if strings.Contains(k, c) {
			return true
		}
	}
	return false
}

// Contenido recorre un JSON ya decodificado (map/slice/string…) y rechaza textos demasiado largos,
// listas enormes y direcciones peligrosas en los campos que guardan enlaces o archivos.
func Contenido(v any) error { return recorrer("", v, 0) }

func recorrer(clave string, v any, prof int) error {
	if prof > 30 {
		return errors.New("contenido demasiado anidado")
	}
	switch t := v.(type) {
	case string:
		if err := Largo(nombre(clave), t, MaxTextoContenido); err != nil {
			return err
		}
		if l := limpio(t); strings.HasPrefix(l, "javascript:") || strings.HasPrefix(l, "vbscript:") {
			return fmt.Errorf("«%s»: %w", nombre(clave), ErrURL)
		}
		// En el contenido libre no se exige http(s) (hay etiquetas con nombre parecido, p. ej. «Bolsa de trabajo»):
		// se bloquean los esquemas que ejecutan código y los enlaces «//otro-sitio».
		if esCampoURL(clave) && (Peligrosa(t) || strings.HasPrefix(strings.TrimSpace(t), "//") || strings.ContainsAny(t, "\\\r\n")) {
			return fmt.Errorf("«%s»: %w", nombre(clave), ErrURL)
		}
	case []any:
		if len(t) > MaxElementosLista {
			return fmt.Errorf("«%s» tiene demasiados elementos (máximo %d)", nombre(clave), MaxElementosLista)
		}
		for _, x := range t {
			if err := recorrer(clave, x, prof+1); err != nil {
				return err
			}
		}
	case map[string]any:
		for k, x := range t {
			if err := recorrer(k, x, prof+1); err != nil {
				return err
			}
		}
	}
	return nil
}

func nombre(c string) string {
	if c == "" {
		return "texto"
	}
	return c
}
