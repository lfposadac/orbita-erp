// Package config lee la configuración desde variables de entorno.
package config

import (
	"errors"
	"os"
	"strings"
	"time"
)

type Config struct {
	Addr        string
	DatabaseURL string
	JWTSecret   []byte
	TokenTTL    time.Duration
	CORSOrigins []string
	AllowSignup bool
	TrustProxy  bool   // confiar en X-Forwarded-For (solo detrás de un proxy propio: nginx, Render)
	DemoMode    bool   // recrea la empresa demo en cada arranque (demos públicas)
	AIBaseURL   string // cualquier endpoint compatible con OpenAI: Ollama, OpenAI, Groq, OpenRouter, DeepSeek, vLLM, LM Studio…
	AIAPIKey    string
	AIModel     string
	AITimeout   time.Duration
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func Load() (Config, error) {
	c := Config{
		Addr:        env("ADDR", ":"+env("PORT", "8080")), // PORT lo definen Render, Railway, Heroku…
		DatabaseURL: env("DATABASE_URL", "postgres://orbita:orbita@localhost:5432/orbita?sslmode=disable"),
		JWTSecret:   []byte(os.Getenv("JWT_SECRET")),
		TokenTTL:    12 * time.Hour,
		AllowSignup: env("ALLOW_SIGNUP", "true") == "true",
		DemoMode:    env("DEMO_MODE", "false") == "true",
		TrustProxy:  env("TRUST_PROXY", "false") == "true",
		AIBaseURL:   strings.TrimRight(env("AI_BASE_URL", ""), "/"),
		AIAPIKey:    os.Getenv("AI_API_KEY"),
		AIModel:     env("AI_MODEL", ""),
		AITimeout:   90 * time.Second,
	}
	if d, err := time.ParseDuration(env("TOKEN_TTL", "12h")); err == nil {
		c.TokenTTL = d
	}
	if d, err := time.ParseDuration(env("AI_TIMEOUT", "90s")); err == nil {
		c.AITimeout = d
	}
	for _, o := range strings.Split(env("CORS_ORIGINS", "http://localhost:5173"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.CORSOrigins = append(c.CORSOrigins, o)
		}
	}
	if len(c.JWTSecret) < 32 {
		return c, errors.New("JWT_SECRET debe tener al menos 32 caracteres")
	}
	return c, nil
}

// AIEnabled indica si hay un proveedor de IA configurado. El ERP funciona igual sin él.
func (c Config) AIEnabled() bool { return c.AIBaseURL != "" && c.AIModel != "" }
