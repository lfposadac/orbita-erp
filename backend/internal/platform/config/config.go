// Package config lee la configuración desde variables de entorno.
package config

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr        string
	DatabaseURL string
	JWTSecret   []byte
	AccessTTL   time.Duration // vida del access token (JWT)
	RefreshTTL  time.Duration // un refresh token caduca si no se usa en este tiempo
	SessionMax  time.Duration // vida máxima de una sesión aunque se renueve
	CORSOrigins []string
	AllowSignup bool
	TrustProxy  bool // confiar en X-Forwarded-For (solo detrás de un proxy propio: nginx, Render)
	// ClientIPHeader: encabezado con la IP real que fija la plataforma y el
	// cliente no puede falsificar (CLIENT_IP_HEADER; en Render: True-Client-IP).
	ClientIPHeader string
	DemoMode       bool   // recrea la empresa demo en cada arranque (demos públicas)
	AIBaseURL      string // cualquier endpoint compatible con OpenAI: Ollama, OpenAI, Groq, OpenRouter, DeepSeek, vLLM, LM Studio…
	AIAPIKey       string
	AIModel        string
	AITimeout      time.Duration
	// MetricsAddr: dirección del servidor de métricas de Prometheus
	// (METRICS_ADDR, p. ej. ":9090"). Vacía = sin métricas. Es un puerto
	// aparte: nunca se publica junto a la API.
	MetricsAddr string
	// EInvoiceProvider: proveedor tecnológico de facturación electrónica DIAN
	// (EINVOICE_PROVIDER). "none" genera número, CUFE y XML sin transmitirlos.
	EInvoiceProvider string
	// DBStatementTimeout corta cualquier consulta que pase de este tiempo
	// (DB_STATEMENT_TIMEOUT, 30 s por defecto).
	DBStatementTimeout time.Duration
	AIMaxConcurrent    int // llamadas simultáneas al proveedor de IA por réplica
	// Production endurece los valores por defecto y rechaza configuraciones
	// peligrosas al arrancar (APP_ENV=production).
	Production bool
	// DataKey cifra datos sensibles en reposo (secretos TOTP). Debe ser distinta
	// de JWT_SECRET: comprometer una no debe comprometer la otra.
	DataKey []byte
	// AuditRetentionDays: días que se conserva la bitácora antes de purgarla
	// (AUDIT_RETENTION_DAYS, 730 por defecto; 0 = no purgar).
	AuditRetentionDays int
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
		Addr:             env("ADDR", ":"+env("PORT", "8080")), // PORT lo definen Render, Railway, Heroku…
		DatabaseURL:      env("DATABASE_URL", "postgres://orbita:orbita@localhost:5432/orbita?sslmode=disable"),
		JWTSecret:        []byte(os.Getenv("JWT_SECRET")),
		AllowSignup:      env("ALLOW_SIGNUP", "true") == "true",
		DemoMode:         env("DEMO_MODE", "false") == "true",
		TrustProxy:       env("TRUST_PROXY", "false") == "true",
		ClientIPHeader:   env("CLIENT_IP_HEADER", ""),
		MetricsAddr:      env("METRICS_ADDR", ""),
		EInvoiceProvider: env("EINVOICE_PROVIDER", "none"),
		AIBaseURL:        strings.TrimRight(env("AI_BASE_URL", ""), "/"),
		AIAPIKey:         os.Getenv("AI_API_KEY"),
		AIModel:          env("AI_MODEL", ""),
		AITimeout:        90 * time.Second,
	}
	c.AIMaxConcurrent = 8
	if n, err := strconv.Atoi(env("AI_MAX_CONCURRENT", "8")); err == nil && n > 0 {
		c.AIMaxConcurrent = n
	}
	c.AuditRetentionDays = 730
	if n, err := strconv.Atoi(env("AUDIT_RETENTION_DAYS", "730")); err == nil && n >= 0 {
		c.AuditRetentionDays = n
	}
	c.DBStatementTimeout = duration("DB_STATEMENT_TIMEOUT", 30*time.Second)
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
	c.Production = env("APP_ENV", "development") == "production"
	c.DataKey = []byte(os.Getenv("DATA_ENCRYPTION_KEY"))
	if len(c.DataKey) == 0 && !c.Production {
		// En desarrollo se deriva de JWT_SECRET con separación de dominio para
		// que todo funcione sin configurar nada. En producción es obligatoria.
		c.DataKey = append([]byte("orbita-dev-data-key:"), c.JWTSecret...)
	}
	return c, c.Validate()
}

// Validate rechaza configuraciones inseguras. En desarrollo solo exige lo
// mínimo; con APP_ENV=production la API no arranca si algo falla (ISO 27002
// 8.9, gestión de la configuración; SOC 2 CC6.1/CC8.1).
func (c Config) Validate() error {
	if len(c.DataKey) < 32 {
		return errors.New("DATA_ENCRYPTION_KEY debe tener al menos 32 caracteres")
	}
	if c.EInvoiceProvider != "" && !slices.Contains(EInvoiceProviders, c.EInvoiceProvider) {
		return fmt.Errorf("EINVOICE_PROVIDER desconocido %q; opciones: %s", c.EInvoiceProvider, strings.Join(EInvoiceProviders, ", "))
	}
	if !c.Production {
		return nil
	}
	var problems []string
	if c.DemoMode {
		problems = append(problems, "DEMO_MODE=true borra y recrea datos en cada arranque")
	}
	if string(c.DataKey) == string(c.JWTSecret) {
		problems = append(problems, "DATA_ENCRYPTION_KEY debe ser distinta de JWT_SECRET")
	}
	low := strings.ToLower(string(c.JWTSecret))
	for _, weak := range []string{"change", "cambia", "secret", "example", "ejemplo", "orbita"} {
		if strings.Contains(low, weak) {
			problems = append(problems, "JWT_SECRET parece un valor de ejemplo; genera uno con: openssl rand -base64 48")
			break
		}
	}
	for _, o := range c.CORSOrigins {
		if o == "*" || strings.HasPrefix(o, "http://") && !strings.Contains(o, "localhost") && !strings.Contains(o, "127.0.0.1") {
			problems = append(problems, "CORS_ORIGINS solo admite orígenes https:// explícitos en producción ("+o+")")
		}
	}
	if c.AccessTTL > time.Hour {
		problems = append(problems, "ACCESS_TOKEN_TTL no debe superar 1h en producción")
	}
	if c.AIBaseURL != "" && strings.HasPrefix(c.AIBaseURL, "http://") && !isPrivateHost(c.AIBaseURL) {
		problems = append(problems, "AI_BASE_URL debe usar https:// salvo que sea un servicio interno (ollama, localhost)")
	}
	if len(problems) > 0 {
		return errors.New("configuración insegura para producción:\n  - " + strings.Join(problems, "\n  - "))
	}
	return nil
}

func isPrivateHost(u string) bool {
	for _, h := range []string{"://localhost", "://127.0.0.1", "://ollama", "://host.docker.internal", "://10.", "://192.168.", "://172."} {
		if strings.Contains(u, h) {
			return true
		}
	}
	return false
}

// EInvoiceProviders son los valores válidos de EINVOICE_PROVIDER. Al agregar un
// proveedor en einvoicing.NewProvider, se agrega aquí también.
var EInvoiceProviders = []string{"none"}

// AIEnabled indica si hay un proveedor de IA configurado. El ERP funciona igual sin él.
func (c Config) AIEnabled() bool { return c.AIBaseURL != "" && c.AIModel != "" }
