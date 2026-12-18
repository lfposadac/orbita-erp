// Package identity gestiona empresas (tenants), usuarios, roles, sesiones y auditoría.
package identity

import (
	"context"
	"time"

	"github.com/go-chi/chi/v5"

	"orbita/internal/platform/auth"
	"orbita/internal/platform/httpx"
	"orbita/internal/platform/session"
)

// AccessIssuer firma access tokens. El handler depende de esta abstracción y
// no de JWT (inversión de dependencias): se puede cambiar el formato del token
// o usar un doble en pruebas sin tocar este paquete.
type AccessIssuer interface {
	Issue(p auth.Principal) (token string, expires time.Time, err error)
}

// Sessions administra los refresh tokens (ver platform/session).
type Sessions interface {
	Start(ctx context.Context, userID, tenantID string) (session.Grant, error)
	Rotate(ctx context.Context, raw string) (session.Grant, error)
	Revoke(ctx context.Context, raw string) error
}

type Handler struct {
	httpx.Base
	tokens      AccessIssuer
	sessions    Sessions
	allowSignup bool
	// failures cuenta contraseñas erróneas por cuenta: frena la fuerza bruta
	// distribuida (muchas IP contra un mismo correo), que el límite por IP no ve.
	failures *httpx.RateLimiter
}

// maxFailuresPerAccount es alto a propósito: frena la fuerza bruta (80 intentos
// por hora en vez de miles) sin que un tercero pueda bloquear fácilmente a un
// usuario legítimo con unos pocos intentos fallidos.
const maxFailuresPerAccount = 20

func New(base httpx.Base, tokens AccessIssuer, sessions Sessions, allowSignup bool) *Handler {
	return &Handler{Base: base, tokens: tokens, sessions: sessions, allowSignup: allowSignup,
		failures: httpx.NewRateLimiter(maxFailuresPerAccount, 15*time.Minute)}
}

// PublicRoutes no requieren sesión (el servidor les aplica rate limiting).
func (h *Handler) PublicRoutes(r chi.Router) {
	r.Post("/api/auth/signup", h.signup)
	r.Post("/api/auth/login", h.login)
}

// SessionRoutes renuevan o cierran la sesión con el refresh token. No exigen
// access token: justo sirven cuando ya venció.
func (h *Handler) SessionRoutes(r chi.Router) {
	r.Post("/api/auth/refresh", h.refresh)
	r.Post("/api/auth/logout", h.logout)
}

func (h *Handler) Routes(r chi.Router) {
	r.Get("/api/me", h.me)
	r.Put("/api/settings", h.updateSettings)
	r.Get("/api/users", h.listUsers)
	r.Post("/api/users", h.createUser)
	r.Patch("/api/users/{id}", h.updateUser)
	r.Get("/api/audit", h.listAudit)
}
