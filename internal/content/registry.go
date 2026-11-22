package content

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"portal-unt-back/internal/platform/validar"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

//go:embed schemas/*.json
var schemasFS embed.FS

var (
	ErrClaveDesconocida = errors.New("sección de contenido desconocida")
	ErrEsquema          = errors.New("contenido inválido")
)

// Definicion describe una sección editable: su esquema alimenta los formularios del panel.
type Definicion struct {
	Clave       string          `json:"clave"`
	Titulo      string          `json:"titulo"`
	Descripcion string          `json:"descripcion"`
	Orden       int             `json:"orden"`
	Schema      json.RawMessage `json:"schema"`
	compilado   *jsonschema.Schema
}

type Registry struct {
	porClave map[string]*Definicion
	lista    []*Definicion
}

func NewRegistry() (*Registry, error) {
	entradas, err := schemasFS.ReadDir("schemas")
	if err != nil {
		return nil, err
	}
	r := &Registry{porClave: map[string]*Definicion{}}
	for _, e := range entradas {
		raw, err := schemasFS.ReadFile("schemas/" + e.Name())
		if err != nil {
			return nil, err
		}
		var meta struct {
			Titulo      string `json:"title"`
			Descripcion string `json:"description"`
			Orden       int    `json:"x-orden"`
		}
		if err := json.Unmarshal(raw, &meta); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		clave := e.Name()[:len(e.Name())-len(".json")]
		c := jsonschema.NewCompiler()
		url := "mem:///" + clave + ".json"
		if err := c.AddResource(url, doc); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		sch, err := c.Compile(url)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		d := &Definicion{Clave: clave, Titulo: meta.Titulo, Descripcion: meta.Descripcion, Orden: meta.Orden, Schema: raw, compilado: sch}
		r.porClave[clave] = d
		r.lista = append(r.lista, d)
	}
	sort.Slice(r.lista, func(i, j int) bool { return r.lista[i].Orden < r.lista[j].Orden })
	return r, nil
}

func (r *Registry) Lista() []*Definicion { return r.lista }

func (r *Registry) Existe(clave string) bool { _, ok := r.porClave[clave]; return ok }

// Validar comprueba el JSON contra el esquema de la sección.
func (r *Registry) Validar(clave string, datos []byte) error {
	d, ok := r.porClave[clave]
	if !ok {
		return ErrClaveDesconocida
	}
	valor, err := jsonschema.UnmarshalJSON(bytes.NewReader(datos))
	if err != nil {
		return fmt.Errorf("%w: JSON inválido", ErrEsquema)
	}
	if err := d.compilado.Validate(valor); err != nil {
		return fmt.Errorf("%w: %s", ErrEsquema, limpiarMensaje(err.Error()))
	}
	var generico any
	if err := json.Unmarshal(datos, &generico); err == nil {
		if err := validar.Contenido(generico); err != nil {
			return fmt.Errorf("%w: %s", ErrEsquema, err.Error())
		}
	}
	return nil
}

var rutaInterna = regexp.MustCompile(`mem:///[A-Za-z0-9_.\-]*#?`)

// limpiarMensaje quita del mensaje de validación las rutas internas del registro de esquemas.
func limpiarMensaje(m string) string { return strings.TrimSpace(rutaInterna.ReplaceAllString(m, "")) }
