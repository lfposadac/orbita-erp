package cache

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCoalescesConcurrentCalls(t *testing.T) {
	c := NewTTL[int](time.Minute, 10)
	var calls atomic.Int32
	release := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := c.Get("t1", func() (int, error) {
				calls.Add(1)
				<-release
				return 42, nil
			})
			if err != nil || v != 42 {
				t.Errorf("valor %d, error %v", v, err)
			}
		}()
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	if n := calls.Load(); n != 1 {
		t.Fatalf("la función corrió %d veces, debía correr 1", n)
	}
}

func TestExpiryInvalidateAndErrors(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := NewTTL[int](30*time.Second, 10)
	c.now = func() time.Time { return now }
	n := 0
	get := func() int {
		v, _ := c.Get("t", func() (int, error) { n++; return n, nil })
		return v
	}
	if get() != 1 || get() != 1 {
		t.Fatal("debía servir de la caché")
	}
	now = now.Add(31 * time.Second)
	if get() != 2 {
		t.Fatal("debía recalcular al vencer")
	}
	c.Invalidate("t")
	if get() != 3 {
		t.Fatal("debía recalcular tras invalidar")
	}
	if _, err := c.Get("e", func() (int, error) { return 0, errors.New("x") }); err == nil {
		t.Fatal("debía propagar el error")
	}
	if v, _ := c.Get("e", func() (int, error) { return 7, nil }); v != 7 {
		t.Fatal("los errores no se guardan")
	}
}

func TestBoundedSize(t *testing.T) {
	c := NewTTL[int](time.Minute, 3)
	for _, k := range []string{"a", "b", "c", "d", "e"} {
		_, _ = c.Get(k, func() (int, error) { return 1, nil })
	}
	if len(c.items) > 3 {
		t.Fatalf("la caché creció a %d claves", len(c.items))
	}
}
