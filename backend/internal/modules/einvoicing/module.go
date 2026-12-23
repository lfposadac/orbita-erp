// Package einvoicing es la facturación electrónica DIAN (anexo técnico 1.9) del
// lado de Órbita: datos fiscales del emisor, resoluciones de numeración con su
// clave técnica cifrada, número consecutivo bajo bloqueo, CUFE, XML UBL 2.1 y
// el código QR. La firma digital y la transmisión las hace un proveedor
// tecnológico autorizado a través de la interfaz Provider (provider.go).
//
// Una factura electrónica no se anula: se corrige con una nota crédito. Por
// eso sales.cancelDocument rechaza anular una factura que ya la tiene.
package einvoicing

import (
	"time"

	"github.com/go-chi/chi/v5"

	"orbita/internal/platform/httpx"
	"orbita/internal/platform/secretbox"
)

type Handler struct {
	httpx.Base
	box      *secretbox.Box
	provider Provider
	// Now es el reloj; las pruebas lo fijan para obtener CUFE reproducibles.
	Now func() time.Time
}

func New(base httpx.Base, box *secretbox.Box, provider Provider) *Handler {
	return &Handler{Base: base, box: box, provider: provider, Now: time.Now}
}

func (h *Handler) Routes(r chi.Router) {
	r.Get("/api/einvoicing", h.getSettings)
	r.Put("/api/einvoicing/profile", h.saveProfile)
	r.Post("/api/einvoicing/resolutions", h.createResolution)
	r.Patch("/api/einvoicing/resolutions/{id}", h.updateResolution)

	r.Post("/api/documents/{id}/einvoice", h.emit)
	r.Get("/api/documents/{id}/einvoice", h.get)
	r.Get("/api/documents/{id}/einvoice/xml", h.getXML)
	r.Post("/api/documents/{id}/einvoice/send", h.send)
}
