// Package reports contiene las consultas analíticas. Son funciones puras sobre
// (tenant, parámetros) que reutilizan el dashboard y el asistente de IA.
package reports

import (
	"time"

	"github.com/go-chi/chi/v5"

	"orbita/internal/platform/cache"
	"orbita/internal/platform/httpx"
)

type Handler struct {
	httpx.Base
	cache *cache.TTL[DashboardData]
}

// dashboardTTL: cuánto puede tener de atraso el tablero si nadie de la empresa
// escribe nada (las escrituras lo invalidan al instante).
const dashboardTTL = 30 * time.Second

func New(base httpx.Base) *Handler {
	return &Handler{Base: base, cache: cache.NewTTL[DashboardData](dashboardTTL, 10_000)}
}

func (h *Handler) Routes(r chi.Router) {
	r.Get("/api/dashboard", h.dashboard)
}
