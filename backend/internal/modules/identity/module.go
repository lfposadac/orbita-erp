// Package identity gestiona empresas (tenants), usuarios, roles, sesiones y auditoría.
package identity

import (
	"time"

	"github.com/go-chi/chi/v5"

	"orbita/internal/platform/auth"
	"orbita/internal/platform/httpx"
)

type Handler struct {
	httpx.Base
	tokens      *auth.Tokens
	allowSignup bool
	// failures cuenta contraseñas erróneas por cuenta: frena la fuerza bruta
	// distribuida (muchas IP contra un mismo correo), que el límite por IP no ve.
	failures *httpx.RateLimiter
}

// maxFailuresPerAccount es alto a propósito: frena la fuerza bruta (80 intentos
// por hora en vez de miles) sin que un tercero pueda bloquear fácilmente a un
// usuario legítimo con unos pocos intentos fallidos.
const maxFailuresPerAccount = 20

func New(base httpx.Base, tokens *auth.Tokens, allowSignup bool) *Handler {
	return &Handler{Base: base, tokens: tokens, allowSignup: allowSignup,
		failures: httpx.NewRateLimiter(maxFailuresPerAccount, 15*time.Minute)}
}

// PublicRoutes no requieren sesión (el servidor les aplica rate limiting).
func (h *Handler) PublicRoutes(r chi.Router) {
	r.Post("/api/auth/signup", h.signup)
	r.Post("/api/auth/login", h.login)
}

func (h *Handler) Routes(r chi.Router) {
	r.Get("/api/me", h.me)
	r.Put("/api/settings", h.updateSettings)
	r.Get("/api/users", h.listUsers)
	r.Post("/api/users", h.createUser)
	r.Patch("/api/users/{id}", h.updateUser)
	r.Get("/api/audit", h.listAudit)
}
