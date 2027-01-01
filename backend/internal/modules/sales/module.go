// Package sales implementa el ciclo comercial: cotización → pedido → factura → pagos,
// y las notas crédito y débito que corrigen una factura.
// Cada transición corre en una transacción con bloqueo de fila del documento.
package sales

import (
	"github.com/go-chi/chi/v5"

	"orbita/internal/platform/httpx"
)

type Handler struct{ httpx.Base }

func New(base httpx.Base) *Handler { return &Handler{Base: base} }

func (h *Handler) Routes(r chi.Router) {
	r.Get("/api/documents", h.listDocuments)
	r.Post("/api/documents", h.createDocument)
	r.Get("/api/documents/{id}", h.getDocument)
	r.Put("/api/documents/{id}", h.updateDocument)
	r.Post("/api/documents/{id}/status", h.setStatus)
	r.Post("/api/documents/{id}/convert", h.convertDocument)
	r.Post("/api/documents/{id}/cancel", h.cancelDocument)
	r.Post("/api/documents/{id}/payments", h.addPayment)
	r.Post("/api/documents/{id}/credit-notes", h.createCreditNote)
	r.Post("/api/documents/{id}/debit-notes", h.createDebitNote)
}
