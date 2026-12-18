// Package assistant expone un asistente conversacional que responde preguntas
// sobre el negocio usando herramientas de solo lectura. Funciona con cualquier
// modelo compatible con la API de OpenAI; si no hay modelo configurado, el resto
// del sistema funciona igual.
package assistant

import (
	"context"

	"github.com/go-chi/chi/v5"

	"orbita/internal/llm"
	"orbita/internal/platform/httpx"
)

type Handler struct {
	httpx.Base
	ai *llm.Client
}

func New(base httpx.Base, ai *llm.Client) *Handler { return &Handler{Base: base, ai: ai} }

func (h *Handler) Routes(r chi.Router) {
	r.Get("/api/ai/status", h.aiStatus)
	r.Post("/api/ai/chat", h.aiChat)
}

type userContext struct {
	Name, Role, Company, Currency string
}

func (h *Handler) loadMe(ctx context.Context, userID, tenantID string) (userContext, error) {
	var u userContext
	err := h.DB.QueryRow(ctx, `SELECT u.name, u.role, t.name, t.currency FROM users u JOIN tenants t ON t.id=u.tenant_id
		WHERE u.id=$1 AND u.tenant_id=$2`, userID, tenantID).Scan(&u.Name, &u.Role, &u.Company, &u.Currency)
	return u, err
}
