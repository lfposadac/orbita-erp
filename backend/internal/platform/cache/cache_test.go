package cache

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type CacheSuite struct {
	suite.Suite
	now time.Time
	c   *TTL[int]
}

func (s *CacheSuite) SetupTest() {
	s.now = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s.c = NewTTL[int](30*time.Second, 10)
	s.c.now = func() time.Time { return s.now }
}

func TestCacheSuite(t *testing.T) {
	suite.Run(t, new(CacheSuite))
}

func value(v int) func(context.Context) (int, error) {
	return func(context.Context) (int, error) { return v, nil }
}

func (s *CacheSuite) TestCoalescesConcurrentCalls() {
	var calls atomic.Int32
	release := make(chan struct{})
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := s.c.Get(context.Background(), "t1", func(context.Context) (int, error) {
				calls.Add(1)
				<-release
				return 42, nil
			})
			s.NoError(err)
			s.Equal(42, v)
		}()
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	s.Equal(int32(1), calls.Load(), "cien llamadas simultáneas deben calcular una sola vez")
}

func (s *CacheSuite) TestServesFromCacheUntilExpiry() {
	n := 0
	get := func() int {
		v, err := s.c.Get(context.Background(), "t", func(context.Context) (int, error) { n++; return n, nil })
		s.Require().NoError(err)
		return v
	}
	s.Equal(1, get())
	s.Equal(1, get(), "dentro del TTL se sirve de la caché")
	s.now = s.now.Add(31 * time.Second)
	s.Equal(2, get(), "al vencer se recalcula")
	s.c.Invalidate("t")
	s.Equal(3, get(), "tras invalidar se recalcula")
}

func (s *CacheSuite) TestErrorsAreNotCached() {
	boom := errors.New("x")
	_, err := s.c.Get(context.Background(), "e", func(context.Context) (int, error) { return 0, boom })
	s.ErrorIs(err, boom)

	v, err := s.c.Get(context.Background(), "e", value(7))
	s.NoError(err)
	s.Equal(7, v)
}

func (s *CacheSuite) TestBoundedSize() {
	c := NewTTL[int](time.Minute, 3)
	for _, k := range []string{"a", "b", "c", "d", "e"} {
		_, err := c.Get(context.Background(), k, value(1))
		s.Require().NoError(err)
	}
	s.LessOrEqual(len(c.items), 3)
}

// Antes: un pánico dejaba la clave «en vuelo» para siempre y todas las
// peticiones siguientes del tablero de esa empresa se quedaban colgadas.
func (s *CacheSuite) TestPanicBecomesErrorAndFreesTheKey() {
	release := make(chan struct{})
	errs := make(chan error, 2)
	for range 2 {
		go func() {
			_, err := s.c.Get(context.Background(), "p", func(context.Context) (int, error) {
				<-release
				panic("falla inesperada")
			})
			errs <- err
		}()
	}
	time.Sleep(20 * time.Millisecond)
	close(release)
	for range 2 {
		select {
		case err := <-errs:
			s.ErrorIs(err, ErrPanic)
			s.ErrorContains(err, "falla inesperada")
		case <-time.After(2 * time.Second):
			s.FailNow("quien esperaba quedó colgado tras el pánico")
		}
	}

	v, err := s.c.Get(context.Background(), "p", value(5))
	s.NoError(err, "la clave queda libre para el siguiente cálculo")
	s.Equal(5, v)
}

// Quien espera deja de hacerlo si su petición se cancela; el cálculo sigue y
// queda en caché para los demás.
func (s *CacheSuite) TestWaiterHonorsItsOwnContext() {
	release := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	got := make(chan error, 1)
	go func() {
		_, err := s.c.Get(ctx, "w", func(context.Context) (int, error) { <-release; return 9, nil })
		got <- err
	}()
	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case err := <-got:
		s.ErrorIs(err, context.Canceled)
	case <-time.After(time.Second):
		s.FailNow("la cancelación del llamador no lo liberó")
	}

	close(release)
	s.Eventually(func() bool {
		v, err := s.c.Get(context.Background(), "w", func(context.Context) (int, error) { return -1, nil })
		return err == nil && v == 9
	}, time.Second, 10*time.Millisecond, "el resultado del cálculo debía quedar en caché")
}

// La cancelación de quien disparó el cálculo no llega a la consulta.
func (s *CacheSuite) TestComputationIsDetachedFromCallerCancellation() {
	ctx, cancel := context.WithCancel(context.Background())
	seen := make(chan error, 1)
	release := make(chan struct{})
	go func() {
		_, _ = s.c.Get(ctx, "d", func(fctx context.Context) (int, error) {
			<-release
			seen <- fctx.Err()
			return 1, nil
		})
	}()
	time.Sleep(20 * time.Millisecond)
	cancel()
	close(release)
	s.NoError(<-seen, "el contexto del cálculo no debe cancelarse con el del llamador")
	// Espera a que el cálculo termine antes de que la suite prepare la siguiente prueba.
	s.Eventually(func() bool {
		_, err := s.c.Get(context.Background(), "d", value(-1))
		return err == nil
	}, time.Second, 5*time.Millisecond)
}

func (s *CacheSuite) TestComputationHasDeadline() {
	s.c.WithTimeout(30 * time.Millisecond)
	_, err := s.c.Get(context.Background(), "slow", func(ctx context.Context) (int, error) {
		<-ctx.Done() // una consulta que respeta el contexto
		return 0, ctx.Err()
	})
	s.ErrorIs(err, context.DeadlineExceeded)
}

func (s *CacheSuite) TestInvalidationDuringFlightIsNotStored() {
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		v, err := s.c.Get(context.Background(), "k", func(context.Context) (int, error) { <-release; return 1, nil })
		s.NoError(err)
		s.Equal(1, v, "quien lo pidió recibe el resultado")
	}()
	time.Sleep(20 * time.Millisecond)
	s.c.Invalidate("k")
	close(release)
	<-done

	v, err := s.c.Get(context.Background(), "k", value(2))
	s.NoError(err)
	s.Equal(2, v, "un cálculo que empezó antes de invalidar no debe quedar guardado")
}

// Prueba de tabla con assert/require fuera de una suite.
func TestNewTTLDefaults(t *testing.T) {
	is, must := assert.New(t), require.New(t)
	c := NewTTL[string](time.Second, 5)
	must.NotNil(c)
	is.Equal(DefaultTimeout, c.timeout)
	is.Equal(5, c.maxKeys)
	is.Same(c, c.WithTimeout(time.Minute))
	is.Equal(time.Minute, c.timeout)
}
