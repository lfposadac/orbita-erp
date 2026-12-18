// Package config lee la configuración desde variables de entorno.
package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr            string
	DatabaseURL     string
	JWTSecret       []byte
	AccessTTL       time.Duration // vida del access token (JWT)
	RefreshTTL      time.Duration // un refresh token caduca si no se usa en este tiempo
	SessionMax      time.Duration // vida máxima de una sesión aunque se renueve
	CORSOrigins     []string
	AllowSignup     bool
	TrustProxy      bool   // confiar en X-Forwarded-For (solo detrás de un proxy propio: nginx, Render)
	DemoMode        bool   // recrea la empresa demo en cada arranque (demos públicas)
	AIBaseURL       string // cualquier endpoint compatible con OpenAI: Ollama, OpenAI, Groq, OpenRouter, DeepSeek, vLLM, LM Studio…
	AIAPIKey        string
	AIModel         string
	AITimeout       time.Duration
	AIMaxConcurrent int // llamadas simultáneas al proveedor de IA por réplica
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func duration(key string, def time.Duration) time.Duration {
	if d, err := time.ParseDuration(env(key, "")); err == nil && d > 0 {
		return d
	}
	return def
}

func Load() (Config, error) {
	c := Config{
		Addr:        env("ADDR", ":"+env("PORT", "8080")), // PORT lo definen Render, Railway, Heroku…
		DatabaseURL: env("DATABASE_URL", "postgres://orbita:orbita@localhost:5432/orbita?sslmode=disable"),
		JWTSecret:   []byte(os.Getenv("JWT_SECRET")),
		AllowSignup: env("ALLOW_SIGNUP", "true") == "true",
		DemoMode:    env("DEMO_MODE", "false") == "true",
		TrustProxy:  env("TRUST_PROXY", "false") == "true",
		AIBaseURL:   strings.TrimRight(env("AI_BASE_URL", ""), "/"),
		AIAPIKey:    os.Getenv("AI_API_KEY"),
		AIModel:     env("AI_MODEL", ""),
		AITimeout:   90 * time.Second,
	}
	c.AIMaxConcurrent = 8
	if n, err := strconv.Atoi(env("AI_MAX_CONCURRENT", "8")); err == nil && n > 0 {
		c.AIMaxConcurrent = n
	}
	c.AccessTTL = duration("ACCESS_TOKEN_TTL", 15*time.Minute)
	c.RefreshTTL = duration("REFRESH_TOKEN_TTL", 24*time.Hour)
	c.SessionMax = duration("SESSION_MAX_TTL", 7*24*time.Hour)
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
