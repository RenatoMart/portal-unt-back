package httpapi

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"portal-unt-back/internal/platform/httpx"
	"portal-unt-back/internal/realtime"
	"portal-unt-back/internal/tenant"
)

// hostsPermitidos: los orígenes de CORS (sin esquema) pueden abrir el WebSocket además del propio host.
func hostsPermitidos(origenes []string) []string {
	out := []string{}
	for _, o := range origenes {
		if u, err := url.Parse(strings.TrimSpace(o)); err == nil && u.Host != "" {
			out = append(out, u.Host)
		}
	}
	return out
}

// puedeSala aplica a las salas los mismos permisos que el panel: solo entra quien puede editar ese ámbito.
// Salas: contenido:{tipo}:{id}:{clave} · docente:{id} · noticia:{id} · escuela:{id} (listas de la escuela).
func (a *API) puedeSala(ctx context.Context, uid int64, sala string) bool {
	u, err := a.Auth.PorID(ctx, uid)
	if err != nil {
		return false
	}
	p := strings.Split(sala, ":")
	id := func(i int) int64 {
		if len(p) <= i {
			return 0
		}
		n, _ := strconv.ParseInt(p[i], 10, 64)
		return n
	}
	var amb tenant.Ambito
	switch p[0] {
	case "contenido":
		if len(p) != 4 || !tenant.TipoValido(p[1]) || id(2) == 0 {
			return false
		}
		amb = tenant.Ambito{Tipo: p[1], ID: id(2)}
	case "escuela":
		amb = tenant.Ambito{Tipo: tenant.Escuela, ID: id(1)}
	case "docente":
		d, err := a.Docentes.Get(ctx, id(1))
		if err != nil {
			return false
		}
		amb = tenant.Ambito{Tipo: tenant.Escuela, ID: d.EscuelaID}
	case "noticia":
		n, err := a.Noticias.Get(ctx, id(1))
		if err != nil {
			return false
		}
		amb = tenant.Ambito{Tipo: tenant.Escuela, ID: n.EscuelaID}
	default:
		return false
	}
	cadena, err := a.Tenant.Cadena(ctx, amb)
	return err == nil && u.Puede(cadena)
}

// wsTicket entrega un pase de un solo uso para abrir el WebSocket.
func (a *API) wsTicket(w http.ResponseWriter, r *http.Request) {
	u := usuarioDe(r)
	httpx.JSON(w, http.StatusOK, map[string]string{"ticket": a.Hub.NuevoTicket(realtime.Persona{ID: u.ID, Nombre: u.Nombre})})
}

func (a *API) persona(r *http.Request) *realtime.Persona {
	u := usuarioDe(r)
	return &realtime.Persona{ID: u.ID, Nombre: u.Nombre}
}

// avisarCambio notifica a quienes tienen abierto ese recurso que alguien guardó (con la nueva versión).
func (a *API) avisarCambio(r *http.Request, sala string, version int, accion string) {
	a.Hub.Publicar(realtime.Mensaje{Tipo: "cambio", Sala: sala, Version: version, Por: a.persona(r), Accion: accion})
}

// avisarLista notifica que cambió la lista de docentes/noticias de una escuela (las pantallas de lista se refrescan).
func (a *API) avisarLista(r *http.Request, escuelaID int64, recurso string) {
	a.Hub.Publicar(realtime.Mensaje{Tipo: "lista", Sala: "escuela:" + strconv.FormatInt(escuelaID, 10), Recurso: recurso, Por: a.persona(r)})
}
