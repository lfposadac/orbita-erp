// Package inventory maneja el catálogo de productos y el kardex de movimientos de stock.
// El stock nunca se edita directamente: solo cambia mediante movimientos trazables.
package inventory

import (
	"github.com/go-chi/chi/v5"

	"orbita/internal/platform/httpx"
)

type Handler struct{ httpx.Base }

func New(base httpx.Base) *Handler { return &Handler{Base: base} }

func (h *Handler) Routes(r chi.Router) {
	r.Get("/api/products", h.listProducts)
	r.Post("/api/products", h.createProduct)
	r.Put("/api/products/{id}", h.updateProduct)
	r.Post("/api/products/{id}/adjust", h.adjustStock)
	r.Get("/api/products/{id}/movements", h.listMovements)
}
