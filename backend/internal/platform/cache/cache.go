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
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// ErrPanic envuelve un pánico ocurrido en la función de cálculo: se entrega
// como error a todos los que esperaban, en vez de dejarlos colgados.
var ErrPanic = errors.New("cache: el cálculo entró en pánico")

// DefaultTimeout acota cada cálculo cuando el llamador no da uno menor.
const DefaultTimeout = 15 * time.Second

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
	timeout  time.Duration
	items    map[string]entry[V]
	inflight map[string]*call[V]
	gen      map[string]uint64 // sube con cada Invalidate: descarta cálculos en vuelo ya obsoletos
	now      func() time.Time
}

func NewTTL[V any](ttl time.Duration, maxKeys int) *TTL[V] {
	return &TTL[V]{ttl: ttl, maxKeys: maxKeys, timeout: DefaultTimeout, items: map[string]entry[V]{},
		inflight: map[string]*call[V]{}, gen: map[string]uint64{}, now: time.Now}
}

// WithTimeout cambia el tiempo máximo de cada cálculo.
func (c *TTL[V]) WithTimeout(d time.Duration) *TTL[V] {
	c.timeout = d
	return c
}

// Get devuelve el valor vigente o lo calcula con fn una sola vez, aunque haya
// muchas llamadas concurrentes con la misma clave. Los errores no se guardan.
//
// Contexto y concurrencia:
//   - El cálculo corre en su propia goroutine con un contexto desligado del de
//     quien lo disparó (context.WithoutCancel) y con tiempo límite: si ese
//     primer cliente cierra la pestaña, los demás que esperan no reciben un
//     error, y una consulta trabada no deja a nadie esperando para siempre.
//   - Cada llamador espera con su propio ctx: si su petición se cancela, deja
//     de esperar de inmediato (el cálculo sigue para los demás).
//   - Un pánico en fn se convierte en ErrPanic para todos y la clave queda libre.
func (c *TTL[V]) Get(ctx context.Context, key string, fn func(context.Context) (V, error)) (V, error) {
	c.mu.Lock()
	if e, ok := c.items[key]; ok && c.now().Before(e.exp) {
		c.mu.Unlock()
		return e.val, nil
	}
	cl, ok := c.inflight[key]
	if !ok {
		cl = &call[V]{done: make(chan struct{})}
		c.inflight[key] = cl
		go c.compute(ctx, key, cl, c.gen[key], fn)
	}
	c.mu.Unlock()

	select {
	case <-cl.done:
		return cl.val, cl.err
	case <-ctx.Done():
		var zero V
		return zero, ctx.Err()
	}
}

func (c *TTL[V]) compute(parent context.Context, key string, cl *call[V], gen uint64, fn func(context.Context) (V, error)) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), c.timeout)
	defer cancel()
	defer func() {
		if r := recover(); r != nil {
			var zero V
			cl.val, cl.err = zero, fmt.Errorf("%w: %v", ErrPanic, r)
		}
		c.mu.Lock()
		delete(c.inflight, key)
		// Si alguien invalidó la clave mientras calculábamos, el resultado puede
		// no incluir ese cambio: se entrega a quienes esperaban, pero no se guarda.
		if cl.err == nil && c.gen[key] == gen {
			if len(c.items) >= c.maxKeys {
				c.evictLocked()
			}
			c.items[key] = entry[V]{val: cl.val, exp: c.now().Add(c.ttl)}
		}
		c.mu.Unlock()
		close(cl.done)
	}()
	cl.val, cl.err = fn(ctx)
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
