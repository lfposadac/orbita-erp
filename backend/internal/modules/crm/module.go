// Package crm cubre contactos (empresas y personas), pipeline de negocios y actividades.
package crm

import (
	"github.com/go-chi/chi/v5"

	"orbita/internal/platform/httpx"
)

type Handler struct{ httpx.Base }

func New(base httpx.Base) *Handler { return &Handler{Base: base} }

func (h *Handler) Routes(r chi.Router) {
	r.Get("/api/contacts", h.listContacts)
	r.Post("/api/contacts", h.createContact)
	r.Get("/api/contacts/{id}", h.getContact)
	r.Put("/api/contacts/{id}", h.updateContact)
	r.Delete("/api/contacts/{id}", h.deleteContact)

	r.Get("/api/stages", h.listStages)
	r.Get("/api/deals", h.listDeals)
	r.Post("/api/deals", h.createDeal)
	r.Put("/api/deals/{id}", h.updateDeal)
	r.Patch("/api/deals/{id}/stage", h.moveDeal)
	r.Delete("/api/deals/{id}", h.deleteDeal)

	r.Get("/api/activities", h.listActivities)
	r.Post("/api/activities", h.createActivity)
	r.Patch("/api/activities/{id}", h.toggleActivity)
	r.Delete("/api/activities/{id}", h.deleteActivity)
}
