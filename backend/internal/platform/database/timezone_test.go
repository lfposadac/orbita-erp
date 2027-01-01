package database

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionTimeZone(t *testing.T) {
	for in, want := range map[string]string{
		"America/Bogota":  "America/Bogota",
		":America/Bogota": "America/Bogota",
		" UTC ":           "UTC",
		"":                "",
		"Local":           "",
		"Mars/Olympus":    "",
		"/etc/localtime":  "",
		"America/Bogota'": "",
	} {
		assert.Equal(t, want, sessionTimeZone(in), in)
	}
}

// La sesión de PostgreSQL usa la zona del proceso: current_date es el mismo
// día que calcula Go, también de 7 p. m. a medianoche en Colombia.
func TestOpenUsesTheProcessTimeZone(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL no definida")
	}
	t.Setenv("TZ", "America/Bogota")
	pool, err := Open(context.Background(), url, Options{})
	require.NoError(t, err)
	defer pool.Close()
	var tz string
	require.NoError(t, pool.QueryRow(context.Background(), `SHOW timezone`).Scan(&tz))
	assert.Equal(t, "America/Bogota", tz)
	var same bool
	require.NoError(t, pool.QueryRow(context.Background(), `SELECT current_date = (now() AT TIME ZONE 'America/Bogota')::date`).Scan(&same))
	assert.True(t, same)
}
