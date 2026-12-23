package config

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func base() Config {
	return Config{
		JWTSecret: []byte("Zm9vYmFyYmF6cXV4MTIzNDU2Nzg5MGFiY2RlZmdoaWpr"), DataKey: []byte(strings.Repeat("d", 40)),
		AccessTTL: 15 * time.Minute, CORSOrigins: []string{"https://app.ejemplo.co"}, Production: true,
	}
}

func TestProductionAcceptsSaneConfig(t *testing.T) {
	require.NoError(t, base().Validate())
}

func TestProductionRejectsInsecureSettings(t *testing.T) {
	cases := map[string]func(*Config){
		"demo":         func(c *Config) { c.DemoMode = true },
		"misma clave":  func(c *Config) { c.DataKey = c.JWTSecret },
		"jwt ejemplo":  func(c *Config) { c.JWTSecret = []byte("cambia-esto-por-un-secreto-largo-de-verdad") },
		"cors *":       func(c *Config) { c.CORSOrigins = []string{"*"} },
		"cors http":    func(c *Config) { c.CORSOrigins = []string{"http://app.ejemplo.co"} },
		"ttl largo":    func(c *Config) { c.AccessTTL = 12 * time.Hour },
		"ia sin https": func(c *Config) { c.AIBaseURL = "http://api.proveedor.com/v1" },
		"clave corta":  func(c *Config) { c.DataKey = []byte("corta") },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			c := base()
			mutate(&c)
			assert.Error(t, c.Validate())
		})
	}
}

func TestDevelopmentIsLenient(t *testing.T) {
	c := base()
	c.Production, c.DemoMode, c.CORSOrigins = false, true, []string{"*"}
	assert.NoError(t, c.Validate(), "en desarrollo no se exige lo de producción")
}

func TestInternalOllamaOverHTTPIsAllowed(t *testing.T) {
	c := base()
	c.AIBaseURL = "http://ollama:11434/v1"
	assert.NoError(t, c.Validate())
}

func TestLoadReadsTimeoutsAndClientIPHeader(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("j", 40))
	t.Setenv("DB_STATEMENT_TIMEOUT", "12s")
	t.Setenv("CLIENT_IP_HEADER", "True-Client-IP")
	t.Setenv("METRICS_ADDR", "127.0.0.1:9090")
	c, err := Load()
	require.NoError(t, err)
	assert.Equal(t, 12*time.Second, c.DBStatementTimeout)
	assert.Equal(t, "True-Client-IP", c.ClientIPHeader)
	assert.Equal(t, "127.0.0.1:9090", c.MetricsAddr)

	t.Setenv("DB_STATEMENT_TIMEOUT", "no-es-duracion")
	c, err = Load()
	require.NoError(t, err)
	assert.Equal(t, 30*time.Second, c.DBStatementTimeout, "un valor inválido usa el predeterminado")
}
