// Package cache ofrece una caché en memoria con vencimiento y coalescencia de
// peticiones (como singleflight): si cien personas de la misma empresa abren
// el tablero a la vez, la consulta corre una sola vez y todas reciben el
// resultado.
//
// Es local a cada réplica de la API. Con varias réplicas cada una calcula su
// propia copia; para el tablero (datos agregados que toleran segundos de
// retraso) eso basta y evita depender de Redis.
package cache

import (
	"sync"
	"time"
)

type entry[V any] struct {
	val V
	exp time.Time
}

type call[V any] struct {
	done chan struct{}
	val  V
	err  error
}

// TTL guarda valores por clave durante ttl. maxKeys acota la memoria.
type TTL[V any] struct {
	mu       sync.Mutex
	ttl      time.Duration
	maxKeys  int
	items    map[string]entry[V]
	inflight map[string]*call[V]
	gen      map[string]uint64 // sube con cada Invalidate: descarta cálculos en vuelo ya obsoletos
	now      func() time.Time
}

func NewTTL[V any](ttl time.Duration, maxKeys int) *TTL[V] {
	return &TTL[V]{ttl: ttl, maxKeys: maxKeys, items: map[string]entry[V]{}, inflight: map[string]*call[V]{}, gen: map[string]uint64{}, now: time.Now}
}

// Get devuelve el valor vigente o lo calcula con fn una sola vez, aunque haya
// muchas llamadas concurrentes con la misma clave. Los errores no se guardan.
func (c *TTL[V]) Get(key string, fn func() (V, error)) (V, error) {
	c.mu.Lock()
	if e, ok := c.items[key]; ok && c.now().Before(e.exp) {
		c.mu.Unlock()
		return e.val, nil
	}
	if cl, ok := c.inflight[key]; ok {
		c.mu.Unlock()
		<-cl.done
		return cl.val, cl.err
	}
	cl := &call[V]{done: make(chan struct{})}
	c.inflight[key] = cl
	gen := c.gen[key]
	c.mu.Unlock()

	cl.val, cl.err = fn()

	c.mu.Lock()
	delete(c.inflight, key)
	// Si alguien invalidó la clave mientras calculábamos, el resultado puede
	// no incluir ese cambio: se entrega a quien lo pidió, pero no se guarda.
	if cl.err == nil && c.gen[key] == gen {
		if len(c.items) >= c.maxKeys {
			c.evictLocked()
		}
		c.items[key] = entry[V]{val: cl.val, exp: c.now().Add(c.ttl)}
	}
	c.mu.Unlock()
	close(cl.done)
	return cl.val, cl.err
}

// Invalidate descarta la clave; la siguiente lectura recalcula.
func (c *TTL[V]) Invalidate(key string) {
	c.mu.Lock()
	delete(c.items, key)
	c.gen[key]++
	c.mu.Unlock()
}

// evictLocked borra los vencidos y, si sigue lleno, cualquier clave (el mapa
// de Go no tiene orden: es una expulsión aleatoria, suficiente aquí).
func (c *TTL[V]) evictLocked() {
	now := c.now()
	for k, e := range c.items {
		if !now.Before(e.exp) {
			delete(c.items, k)
		}
	}
	for k := range c.items {
		if len(c.items) < c.maxKeys {
			break
		}
		delete(c.items, k)
	}
	if len(c.gen) > 4*c.maxKeys {
		c.gen = map[string]uint64{}
	}
}
