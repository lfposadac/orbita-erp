// Package reports contiene las consultas analíticas. Son funciones puras sobre
// (tenant, parámetros) que reutilizan el dashboard y el asistente de IA.
package reports

import (
	"github.com/go-chi/chi/v5"

	"orbita/internal/platform/httpx"
)

type Handler struct{ httpx.Base }

func New(base httpx.Base) *Handler { return &Handler{Base: base} }

func (h *Handler) Routes(r chi.Router) {
	r.Get("/api/dashboard", h.dashboard)
}
