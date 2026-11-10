// Package memo: caché en memoria con vencimiento. Sirve para no repetir consultas a la base remota
// (cada ida y vuelta a Neon cuesta ~250 ms): su valor cero ya es utilizable.
package memo

import (
	"sync"
	"time"
)

type entrada[V any] struct {
	v   V
	exp time.Time
}

type Cache[K comparable, V any] struct {
	mu  sync.Mutex
	m   map[K]entrada[V]
	Max int // 0 = sin límite
}

func (c *Cache[K, V]) Get(k K) (v V, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[k]
	if !ok || time.Now().After(e.exp) {
		if ok {
			delete(c.m, k)
		}
		return v, false
	}
	return e.v, true
}

func (c *Cache[K, V]) Set(k K, v V, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[K]entrada[V]{}
	}
	if c.Max > 0 && len(c.m) >= c.Max {
		now := time.Now()
		for key, e := range c.m {
			if now.After(e.exp) {
				delete(c.m, key)
			}
		}
		if len(c.m) >= c.Max { // sigue lleno: se vacía (más simple y seguro que elegir víctimas)
			c.m = map[K]entrada[V]{}
		}
	}
	c.m[k] = entrada[V]{v: v, exp: time.Now().Add(ttl)}
}

// Clear descarta todo (se llama tras cualquier escritura).
func (c *Cache[K, V]) Clear() {
	c.mu.Lock()
	c.m = nil
	c.mu.Unlock()
}
