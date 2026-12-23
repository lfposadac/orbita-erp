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

// AccessIssuer firma access tokens y los tokens intermedios de MFA. El
// handler depende de esta abstracción y no de JWT (inversión de
// dependencias): se puede cambiar el formato o usar un doble en pruebas.
type AccessIssuer interface {
	Issue(p auth.Principal) (token string, expires time.Time, err error)
	IssueMFAChallenge(userID, tenantID string) (string, error)
	ParseMFAChallenge(raw string) (userID, tenantID string, err error)
}

// Sealer cifra y descifra datos sensibles en reposo (secretos TOTP).
type Sealer interface {
	Seal(plain, aad []byte) ([]byte, error)
	Open(sealed, aad []byte) ([]byte, error)
}

// Sessions administra los refresh tokens (ver platform/session).
type Sessions interface {
	Start(ctx context.Context, userID, tenantID string) (session.Grant, error)
	Rotate(ctx context.Context, raw string) (session.Grant, error)
	Revoke(ctx context.Context, raw string) error
	RevokeUser(ctx context.Context, userID, exceptFamily string) (int64, error)
}

type Handler struct {
	httpx.Base
	tokens      AccessIssuer
	sessions    Sessions
	allowSignup bool
	// failures cuenta contraseñas erróneas por cuenta: frena la fuerza bruta
	// distribuida (muchas IP contra un mismo correo), que el límite por IP no ve.
	failures *httpx.RateLimiter
	// mfaFailures limita códigos de verificación erróneos por usuario: 6
	// dígitos son un millón de combinaciones, 5 intentos por 15 minutos hacen
	// inviable adivinarlos.
	mfaFailures *httpx.RateLimiter
	box         Sealer
	// DemoEmail protege la empresa de la demo pública contra el borrado (vacío fuera de la demo).
	DemoEmail string
	// VisitorKey firma la huella diaria de visitantes de la demo (ver demostats.go).
	VisitorKey []byte
}

// maxFailuresPerAccount es alto a propósito: frena la fuerza bruta (80 intentos
// por hora en vez de miles) sin que un tercero pueda bloquear fácilmente a un
// usuario legítimo con unos pocos intentos fallidos.
const maxFailuresPerAccount = 20

func New(base httpx.Base, tokens AccessIssuer, sessions Sessions, box Sealer, allowSignup bool) *Handler {
	return &Handler{Base: base, tokens: tokens, sessions: sessions, box: box, allowSignup: allowSignup,
		failures:    httpx.NewRateLimiter(maxFailuresPerAccount, 15*time.Minute),
		mfaFailures: httpx.NewRateLimiter(maxMFAFailures, 15*time.Minute)}
}

const maxMFAFailures = 5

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
	r.Post("/api/auth/mfa", h.mfaLogin)
	r.Get("/api/demo/stats", h.demoStats)
	r.Post("/api/demo/visit", h.demoOpened)
}

func (h *Handler) Routes(r chi.Router) {
	r.Get("/api/me", h.me)
	r.Put("/api/settings", h.updateSettings)
	r.Get("/api/users", h.listUsers)
	r.Post("/api/users", h.createUser)
	r.Patch("/api/users/{id}", h.updateUser)
	r.Get("/api/audit", h.listAudit)
	r.Post("/api/me/password", h.changePassword)
	r.Post("/api/me/sessions/revoke", h.revokeOtherSessions)
	r.Post("/api/me/mfa/setup", h.mfaSetup)
	r.Post("/api/me/mfa/enable", h.mfaEnable)
	r.Post("/api/me/mfa/disable", h.mfaDisable)
	r.Post("/api/me/consents", h.acceptConsents)
	r.Get("/api/me/export", h.exportMe)
	r.Get("/api/tenant/export", h.exportTenant)
	r.Delete("/api/tenant", h.deleteTenant)
	r.Delete("/api/users/{id}", h.deleteUser)
}
