package httpx

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRateLimiter(t *testing.T) {
	is := assert.New(t)
	l := NewRateLimiter(3, time.Minute)
	for i := range 3 {
		is.True(l.Allow("1.2.3.4"), "intento %d debió permitirse", i+1)
	}
	is.False(l.Allow("1.2.3.4"), "el cuarto intento se bloquea")
	is.True(l.Allow("5.6.7.8"), "otra IP no se ve afectada")
	is.Equal(3, l.Count("1.2.3.4"))
}

func TestRateLimiterWindowSlides(t *testing.T) {
	is := assert.New(t)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := NewRateLimiter(1, time.Minute)
	l.now = func() time.Time { return now }
	is.True(l.Allow("k"))
	is.False(l.Allow("k"))
	now = now.Add(61 * time.Second)
	is.True(l.Allow("k"), "pasada la ventana se vuelve a permitir")
}

// Con más de 10.000 claves activas, la purga corre a lo sumo una vez por
// ventana y elimina solo las inactivas.
func TestRateLimiterSweepIsBoundedAndKeepsActiveKeys(t *testing.T) {
	is := assert.New(t)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := NewRateLimiter(5, time.Minute)
	l.now = func() time.Time { return now }
	for i := range maxTrackedKeys + 10 {
		l.Allow(fmt.Sprintf("old-%d", i))
	}
	is.Greater(len(l.hits), maxTrackedKeys, "dentro de la ventana no se purga nada activo")

	now = now.Add(2 * time.Minute) // las anteriores quedan inactivas
	l.Allow("nueva")
	is.Len(l.hits, 1, "la purga elimina las inactivas y conserva la nueva")
	is.Equal(now, l.lastSweep)
}

func TestValidators(t *testing.T) {
	tests := []struct {
		name string
		got  bool
		want bool
	}{
		{"uuid válido", ValidUUID("2f1b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d"), true},
		{"uuid con inyección", ValidUUID("1; DROP TABLE users"), false},
		{"correo válido", ValidEmail("ana@empresa.co"), true},
		{"correo con nombre", ValidEmail("Ana <ana@empresa.co>"), false},
		{"correo sin arroba", ValidEmail("nope"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.got)
		})
	}
}

func TestTrimAndRound(t *testing.T) {
	is := assert.New(t)
	is.Equal("ñan", Trim("  ñandú  ", 3), "Trim cuenta runas, no bytes")
	is.InDelta(2.68, Round2(2.675), 0.011)
	is.LessOrEqual(Round2(-1.005), -1.0)
}
