// Package realtime: presencia y avisos de cambio entre quienes editan a la vez (WebSocket).
//
// Cada recurso editable tiene una «sala» (p. ej. "docente:5" o "contenido:escuela:1:identidad").
// Quien abre una pantalla de edición entra en la sala: el resto ve que está ahí, y cuando alguien
// guarda se avisa a todos los de la sala con la nueva versión.
package realtime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/coder/websocket"
)

type Persona struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
}

// Presente es una persona dentro de una sala.
type Presente struct {
	Persona
	Desde time.Time `json:"desde"`
}

// Mensaje es lo que el servidor envía a los navegadores.
type Mensaje struct {
	Tipo     string     `json:"tipo"` // presencia | cambio | lista
	Sala     string     `json:"sala"`
	Personas []Presente `json:"personas,omitempty"`
	Version  int        `json:"version,omitempty"`
	Por      *Persona   `json:"por,omitempty"`
	Accion   string     `json:"accion,omitempty"` // guardado | eliminado | creado
	Recurso  string     `json:"recurso,omitempty"`
}

type entrante struct {
	Tipo string `json:"tipo"`
	Sala string `json:"sala"`
}

type cliente struct {
	persona Persona
	salas   map[string]time.Time
	salida  chan []byte
}

type ticket struct {
	persona Persona
	expira  time.Time
}

type Hub struct {
	// Autorizar decide si la persona puede entrar a la sala (mismos permisos que el panel).
	Autorizar func(ctx context.Context, personaID int64, sala string) bool
	// Origenes permitidos para el WebSocket (hosts, p. ej. "localhost:5174"); el propio host siempre se acepta.
	Origenes []string

	mu       sync.Mutex
	clientes map[*cliente]struct{}
	salas    map[string]map[*cliente]struct{}
	tickets  map[string]ticket
}

func NewHub() *Hub {
	return &Hub{clientes: map[*cliente]struct{}{}, salas: map[string]map[*cliente]struct{}{}, tickets: map[string]ticket{}}
}

// NuevoTicket emite un pase de un solo uso (60 s) para abrir el WebSocket: el navegador no puede
// enviar la cabecera Authorization en un WebSocket, y así el token de sesión no viaja en la URL.
func (h *Hub) NuevoTicket(p Persona) string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	t := hex.EncodeToString(b)
	h.mu.Lock()
	defer h.mu.Unlock()
	for k, v := range h.tickets {
		if time.Now().After(v.expira) {
			delete(h.tickets, k)
		}
	}
	h.tickets[t] = ticket{persona: p, expira: time.Now().Add(60 * time.Second)}
	return t
}

func (h *Hub) canjear(t string) (Persona, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	v, ok := h.tickets[t]
	delete(h.tickets, t)
	if !ok || time.Now().After(v.expira) {
		return Persona{}, false
	}
	return v.persona, true
}

// Publicar envía un mensaje a todos los que están en la sala.
func (h *Hub) Publicar(m Mensaje) {
	b, _ := json.Marshal(m)
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.salas[m.Sala] {
		select {
		case c.salida <- b:
		default: // cliente lento: se omite este aviso (la próxima presencia lo pone al día)
		}
	}
}

// presentes arma la lista sin repetir personas (una persona con dos pestañas cuenta una vez). Debe llamarse con h.mu tomado.
func (h *Hub) presentes(sala string) []Presente {
	vistos := map[int64]Presente{}
	for c := range h.salas[sala] {
		d := c.salas[sala]
		if p, ok := vistos[c.persona.ID]; !ok || d.Before(p.Desde) {
			vistos[c.persona.ID] = Presente{Persona: c.persona, Desde: d}
		}
	}
	out := make([]Presente, 0, len(vistos))
	for _, p := range vistos {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Desde.Before(out[j].Desde) })
	return out
}

func (h *Hub) anunciarPresencia(sala string) {
	h.mu.Lock()
	m := Mensaje{Tipo: "presencia", Sala: sala, Personas: h.presentes(sala)}
	b, _ := json.Marshal(m)
	for c := range h.salas[sala] {
		select {
		case c.salida <- b:
		default:
		}
	}
	h.mu.Unlock()
}

func (h *Hub) entrar(c *cliente, sala string) {
	h.mu.Lock()
	if _, ya := c.salas[sala]; !ya {
		c.salas[sala] = time.Now()
		if h.salas[sala] == nil {
			h.salas[sala] = map[*cliente]struct{}{}
		}
		h.salas[sala][c] = struct{}{}
	}
	h.mu.Unlock()
	h.anunciarPresencia(sala)
}

func (h *Hub) salir(c *cliente, sala string) {
	h.mu.Lock()
	delete(c.salas, sala)
	if s := h.salas[sala]; s != nil {
		delete(s, c)
		if len(s) == 0 {
			delete(h.salas, sala)
		}
	}
	h.mu.Unlock()
	h.anunciarPresencia(sala)
}

// Handler atiende GET /api/v1/panel/ws?ticket=...
func (h *Hub) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		persona, ok := h.canjear(r.URL.Query().Get("ticket"))
		if !ok {
			http.Error(w, "ticket inválido o vencido", http.StatusUnauthorized)
			return
		}
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: h.Origenes})
		if err != nil {
			return // Accept ya respondió
		}
		defer conn.CloseNow()
		conn.SetReadLimit(4096)

		c := &cliente{persona: persona, salas: map[string]time.Time{}, salida: make(chan []byte, 32)}
		h.mu.Lock()
		h.clientes[c] = struct{}{}
		h.mu.Unlock()
		ctx, cancelar := context.WithCancel(r.Context())
		defer cancelar()
		defer func() {
			h.mu.Lock()
			delete(h.clientes, c)
			salas := make([]string, 0, len(c.salas))
			for s := range c.salas {
				salas = append(salas, s)
			}
			h.mu.Unlock()
			for _, s := range salas {
				h.salir(c, s)
			}
		}()

		go func() { // escritor
			for {
				select {
				case b := <-c.salida:
					wctx, cc := context.WithTimeout(ctx, 10*time.Second)
					err := conn.Write(wctx, websocket.MessageText, b)
					cc()
					if err != nil {
						cancelar()
						return
					}
				case <-ctx.Done():
					return
				}
			}
		}()

		for { // lector: el navegador manda «ping» cada ~25 s; sin noticias en 70 s se cierra
			rctx, cc := context.WithTimeout(ctx, 70*time.Second)
			_, data, err := conn.Read(rctx)
			cc()
			if err != nil {
				return
			}
			var e entrante
			if json.Unmarshal(data, &e) != nil {
				continue
			}
			switch e.Tipo {
			case "entrar":
				if len(e.Sala) > 0 && len(e.Sala) < 200 && h.Autorizar != nil && h.Autorizar(ctx, c.persona.ID, e.Sala) {
					h.entrar(c, e.Sala)
				} else {
					log.Printf("ws: %s no autorizado en %q", c.persona.Nombre, e.Sala)
				}
			case "salir":
				h.salir(c, e.Sala)
			}
		}
	}
}
