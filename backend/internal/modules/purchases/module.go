// Package purchases maneja las compras: órdenes de compra a proveedores y su
// recepción, que suma inventario y actualiza el costo promedio de cada
// producto (inventory.ReceiveStock). Un proveedor es cualquier contacto del CRM.
//
// Ciclo: borrador → enviada → recibida parcialmente → recibida; se anula solo
// mientras no se haya recibido nada. Las reglas están en rules.go.
package purchases

import (
	"github.com/go-chi/chi/v5"

	"orbita/internal/platform/httpx"
)

type Handler struct{ httpx.Base }

func New(base httpx.Base) *Handler { return &Handler{Base: base} }

func (h *Handler) Routes(r chi.Router) {
	r.Get("/api/purchases", h.list)
	r.Post("/api/purchases", h.create)
	r.Get("/api/purchases/{id}", h.get)
	r.Put("/api/purchases/{id}", h.update)
	r.Patch("/api/purchases/{id}/status", h.setStatus)
	r.Post("/api/purchases/{id}/receive", h.receive)
	r.Post("/api/purchases/{id}/cancel", h.cancel)
}
