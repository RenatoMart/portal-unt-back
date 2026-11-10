package httpx

import (
	"sync"
	"time"
)

// Limitador permite n peticiones por ventana y clave (en memoria; suficiente para el formulario público).
type Limitador struct {
	mu      sync.Mutex
	N       int
	Ventana time.Duration
	hits    map[string][]time.Time
	ultima  time.Time // última limpieza completa
}

func NuevoLimitador(n int, ventana time.Duration) *Limitador {
	return &Limitador{N: n, Ventana: ventana, hits: map[string][]time.Time{}}
}

func (l *Limitador) Permitir(clave string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	ahora := time.Now()
	corte := ahora.Add(-l.Ventana)
	if len(l.hits) > 20000 { // tope: un atacante no puede llenar la memoria inventando claves
		if ahora.Sub(l.ultima) > time.Second { // limpiar es O(n): como mucho una vez por segundo
			l.purgar(corte)
			l.ultima = ahora
		}
		if len(l.hits) > 20000 {
			return false
		}
	}
	vivos := l.hits[clave][:0]
	for _, t := range l.hits[clave] {
		if t.After(corte) {
			vivos = append(vivos, t)
		}
	}
	if len(vivos) >= l.N {
		l.hits[clave] = vivos
		return false
	}
	l.hits[clave] = append(vivos, ahora)
	return true
}

// Reiniciar olvida los intentos de una clave (p. ej. tras un acceso correcto).
func (l *Limitador) Reiniciar(clave string) {
	l.mu.Lock()
	delete(l.hits, clave)
	l.mu.Unlock()
}

func (l *Limitador) purgar(corte time.Time) {
	for k, v := range l.hits {
		if len(v) == 0 || !v[len(v)-1].After(corte) {
			delete(l.hits, k)
		}
	}
}
