// Package identity gestiona empresas (tenants), usuarios, roles, sesiones y auditoría.
package identity

import (
	"github.com/go-chi/chi/v5"

	"orbita/internal/platform/auth"
	"orbita/internal/platform/httpx"
)

type Handler struct {
	httpx.Base
	tokens      *auth.Tokens
	allowSignup bool
}

func New(base httpx.Base, tokens *auth.Tokens, allowSignup bool) *Handler {
	return &Handler{Base: base, tokens: tokens, allowSignup: allowSignup}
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
