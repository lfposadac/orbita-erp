// Package server arma el router HTTP: middleware transversal, autenticación
// y el montaje de las rutas de cada módulo.
package server

import (
	"context"
	"crypto/sha256"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"orbita/internal/llm"
	"orbita/internal/modules/assistant"
	"orbita/internal/modules/crm"
	"orbita/internal/modules/einvoicing"
	"orbita/internal/modules/identity"
	"orbita/internal/modules/inventory"
	"orbita/internal/modules/purchases"
	"orbita/internal/modules/reports"
	"orbita/internal/modules/sales"
	"orbita/internal/platform/auth"
	"orbita/internal/platform/config"
	"orbita/internal/platform/httpx"
	"orbita/internal/platform/metrics"
	"orbita/internal/platform/secretbox"
	"orbita/internal/platform/session"
)

// Module es lo que cada módulo de negocio expone al servidor.
type Module interface {
	Routes(r chi.Router)
}

// SessionChecker responde si una sesión sigue abierta. authenticate solo
// necesita esto de session.Manager (segregación de interfaces).
type SessionChecker interface {
	Active(ctx context.Context, sessionID string) bool
}

type Server struct {
	cfg      config.Config
	db       *pgxpool.Pool
	tokens   *auth.Tokens
	sessions *session.Manager
	box      *secretbox.Box
	log      *slog.Logger
	metrics  *metrics.Metrics // opcional
	einvoice einvoicing.Provider
}

// WithEInvoiceProvider reemplaza el proveedor de facturación electrónica
// elegido por EINVOICE_PROVIDER (las pruebas usan uno falso).
func (s *Server) WithEInvoiceProvider(p einvoicing.Provider) *Server {
	s.einvoice = p
	return s
}

// WithMetrics activa las métricas de Prometheus (peticiones y asistente).
func (s *Server) WithMetrics(m *metrics.Metrics) *Server {
	s.metrics = m
	return s
}

// New es la raíz de composición: aquí, y solo aquí, se eligen las
// implementaciones concretas (PostgreSQL, JWT HS256, reloj real) que los
// módulos reciben como interfaces.
func New(cfg config.Config, pool *pgxpool.Pool, log *slog.Logger) *Server {
	sessions := session.NewManager(session.NewPGStore(pool), session.Config{RefreshTTL: cfg.RefreshTTL, MaxLifetime: cfg.SessionMax}, nil)
	box, err := secretbox.New(cfg.DataKey)
	if err != nil {
		// config.Validate ya exige la clave: llegar aquí es un error de programación.
		panic(err)
	}
	provider, err := einvoicing.NewProvider(cfg.EInvoiceProvider)
	if err != nil {
		panic(err) // config.Validate ya lo rechaza
	}
	return &Server{cfg: cfg, db: pool, tokens: auth.NewTokens(cfg.JWTSecret, cfg.AccessTTL), sessions: sessions, box: box, log: log,
		einvoice: provider}
}

func (s *Server) Handler() http.Handler {
	base := httpx.Base{DB: s.db, Log: s.log}

	// Interfaz nil (no un *llm.Client nil) cuando la IA está apagada: así la
	// comprobación h.ai == nil del asistente es confiable.
	var model assistant.Chatter
	if s.cfg.AIEnabled() {
		model = llm.NewClient(s.cfg.AIBaseURL, s.cfg.AIAPIKey, s.cfg.AIModel, s.cfg.AITimeout)
	}

	idn := identity.New(base, s.tokens, s.sessions, s.box, s.cfg.AllowSignup)
	if s.cfg.DemoMode {
		idn.DemoEmail = demoEmail
		k := sha256.Sum256(append([]byte("orbita/visits/v1:"), s.cfg.DataKey...))
		idn.VisitorKey = k[:]
	}
	rep := reports.New(base)
	ai := assistant.New(base, model, s.cfg.AIMaxConcurrent)
	if s.metrics != nil {
		ai.Metrics = s.metrics
	}
	modules := []Module{
		idn,
		crm.New(base),
		inventory.New(base),
		sales.New(base),
		purchases.New(base),
		einvoicing.New(base, s.box, s.einvoice),
		rep,
		ai,
	}

	r := chi.NewRouter()
	if s.metrics != nil {
		r.Use(s.metrics.Middleware) // primero: mide también lo que cortan los demás
	}
	r.Use(middleware.RequestID, httpx.ClientIP(s.cfg.TrustProxy, s.cfg.ClientIPHeader), middleware.Recoverer, httpx.Language)
	r.Use(httpx.SecurityHeaders, httpx.CORS(s.cfg.CORSOrigins), httpx.MaxBody(1<<20))

	r.Get("/api/health", s.health)

	r.Group(func(r chi.Router) {
		r.Use(httpx.NewRateLimiter(10, 5*time.Minute).Middleware)
		idn.PublicRoutes(r)
	})

	// Renovar es frecuente (cada ~15 min por pestaña): límite propio, más holgado.
	r.Group(func(r chi.Router) {
		r.Use(httpx.NewRateLimiter(60, 5*time.Minute).Middleware)
		idn.SessionRoutes(r)
	})

	r.Group(func(r chi.Router) {
		r.Use(authenticate(s.tokens, s.sessions, s.db), writeGuard, invalidateOnWrite(rep.InvalidateDashboard))
		for _, m := range modules {
			m.Routes(r)
		}
	})
	return r
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		httpx.Error(w, http.StatusServiceUnavailable, "base de datos no disponible")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// authenticate valida el access token, comprueba que su sesión no se haya
// cerrado (logout o reutilización detectada) y relee rol y estado del usuario:
// una desactivación o un cambio de rol aplican de inmediato aunque el token siga vigente.
func authenticate(tokens *auth.Tokens, sessions SessionChecker, db *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return authHandler(tokens, sessions, db, next)
	}
}

func authHandler(tokens *auth.Tokens, sessions SessionChecker, db *pgxpool.Pool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || raw == "" {
			httpx.Error(w, http.StatusUnauthorized, "no autenticado")
			return
		}
		p, err := tokens.Parse(raw)
		if err != nil || !sessions.Active(r.Context(), p.SessionID) {
			httpx.Error(w, http.StatusUnauthorized, "sesión inválida o expirada")
			return
		}
		var role string
		var active, mfaOn, requireAdmins bool
		err = db.QueryRow(r.Context(), `SELECT u.role, u.active, u.mfa_enabled, t.require_mfa_admins
			FROM users u JOIN tenants t ON t.id=u.tenant_id WHERE u.id=$1 AND u.tenant_id=$2`, p.UserID, p.TenantID).
			Scan(&role, &active, &mfaOn, &requireAdmins)
		if err != nil || !active {
			httpx.Error(w, http.StatusUnauthorized, "usuario inactivo")
			return
		}
		p.Role = auth.Role(role)
		// Política de la empresa: dueños y administradores deben tener MFA. Hasta
		// activarla solo pueden consultar su perfil y activarla.
		if identity.MFARequired(p.Role, requireAdmins) && !mfaOn && !mfaSetupAllowed(r) {
			httpx.ErrorCode(w, http.StatusForbidden, "mfa_setup_required", "tu empresa exige la verificación en dos pasos; actívala en Ajustes > Seguridad")
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), p)))
	})
}

// mfaSetupAllowed: lo único que puede hacer quien debe activar MFA y aún no lo hizo.
func mfaSetupAllowed(r *http.Request) bool {
	switch r.Method + " " + r.URL.Path {
	case "GET /api/me", "POST /api/me/mfa/setup", "POST /api/me/mfa/enable", "POST /api/me/password":
		return true
	}
	return false
}

// invalidateOnWrite descarta el tablero en caché de la empresa después de
// cualquier escritura (crear, editar, convertir, pagar…): quien registra una
// factura y vuelve al inicio la ve reflejada, sin esperar a que venza la caché.
func invalidateOnWrite(invalidate func(tenantID string)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r)
			if r.Method == http.MethodGet || r.Method == http.MethodHead || isAIChat(r) {
				return
			}
			if p, ok := auth.From(r.Context()); ok {
				invalidate(p.TenantID)
			}
		})
	}
}

// writeGuard impide que el rol viewer modifique datos. El chat de IA es de solo lectura.
func writeGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, _ := auth.From(r.Context())
		if r.Method != http.MethodGet && !isAIChat(r) && !p.Role.CanWrite() {
			httpx.Error(w, http.StatusForbidden, "tu rol es de solo lectura")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// isAIChat: preguntar al asistente es un POST que no escribe nada (sus
// herramientas son de solo lectura). Lo puede usar el rol de solo lectura y no
// invalida la caché del tablero.
func isAIChat(r *http.Request) bool {
	return r.URL.Path == "/api/ai/chat" || r.URL.Path == "/api/ai/chat/stream"
}

// demoEmail es la cuenta de la demo pública (ver internal/demo); se repite aquí
// para no importar el paquete demo, que a su vez usa el servidor.
const demoEmail = "demo@orbita.dev"
