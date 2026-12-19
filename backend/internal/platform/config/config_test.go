package config

import (
	"strings"
	"testing"
	"time"
)

func base() Config {
	return Config{
		JWTSecret: []byte("Zm9vYmFyYmF6cXV4MTIzNDU2Nzg5MGFiY2RlZmdoaWpr"), DataKey: []byte(strings.Repeat("d", 40)),
		AccessTTL: 15 * time.Minute, CORSOrigins: []string{"https://app.ejemplo.co"}, Production: true,
	}
}

func TestProductionRejectsInsecureSettings(t *testing.T) {
	if err := base().Validate(); err != nil {
		t.Fatalf("una configuración sana no debe fallar: %v", err)
	}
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
		c := base()
		mutate(&c)
		if c.Validate() == nil {
			t.Errorf("%s: debía rechazarse en producción", name)
		}
	}
	c := base()
	c.Production, c.DemoMode, c.CORSOrigins = false, true, []string{"*"}
	if err := c.Validate(); err != nil {
		t.Fatalf("en desarrollo no se exige lo de producción: %v", err)
	}
	c.AIBaseURL = "http://ollama:11434/v1"
	c.Production, c.DemoMode, c.CORSOrigins = true, false, []string{"https://x.co"}
	if err := c.Validate(); err != nil {
		t.Fatalf("Ollama interno por http es válido: %v", err)
	}
}
