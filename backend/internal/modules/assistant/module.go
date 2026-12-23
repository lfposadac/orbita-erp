// Package assistant expone un asistente conversacional que responde preguntas
// sobre el negocio usando herramientas de solo lectura. Funciona con cualquier
// modelo compatible con la API de OpenAI; si no hay modelo configurado, el resto
// del sistema funciona igual.
package assistant

import (
	"context"
	"time"

	"github.com/go-chi/chi/v5"

	"orbita/internal/llm"
	"orbita/internal/platform/httpx"
)

// Chatter es lo que el asistente necesita del modelo (inversión de
// dependencias): *llm.Client en producción, un mock en las pruebas.
//
// emit recibe el texto a medida que llega y cada herramienta usada; es nil
// cuando la respuesta no va en streaming.
type Chatter interface {
	Run(ctx context.Context, msgs []llm.Message, tools []llm.Tool, emit func(llm.Event)) (llm.Result, error)
	Model() string
}

type Handler struct {
	httpx.Base
	ai Chatter
	// perUser limita preguntas por persona: el modelo cuesta dinero y tiempo.
	perUser *httpx.RateLimiter
	// slots acota las llamadas simultáneas al proveedor de IA. Más allá, se
	// responde «ocupado» en lugar de encolar peticiones de hasta 90 s que
	// agotarían conexiones y la cuota del proveedor.
	slots chan struct{}
	// Metrics recibe cada llamada y herramienta (opcional; nil = sin métricas).
	Metrics Recorder
}

// Recorder registra métricas del asistente sin contenido de la conversación.
type Recorder interface {
	AICall(model, outcome string, streamed bool, d time.Duration, promptTokens, completionTokens int)
	AITool(tool string, known, ok bool, d time.Duration)
}

// Límites por defecto; AI_MAX_CONCURRENT ajusta los cupos simultáneos.
const (
	questionsPerUser = 30
	questionsWindow  = 10 * time.Minute
	// streamMaxDuration acota una conversación en streaming completa (varias
	// rondas con herramientas). WriteTimeout del servidor se extiende hasta aquí.
	streamMaxDuration = 3 * time.Minute
)

// New recibe ai == nil cuando no hay modelo configurado: el resto del
// sistema funciona igual y el asistente responde 503.
func New(base httpx.Base, ai Chatter, maxConcurrent int) *Handler {
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	return &Handler{Base: base, ai: ai, perUser: httpx.NewRateLimiter(questionsPerUser, questionsWindow), slots: make(chan struct{}, maxConcurrent)}
}

func (h *Handler) Routes(r chi.Router) {
	r.Get("/api/ai/status", h.aiStatus)
	r.Post("/api/ai/chat", h.aiChat)
	r.Post("/api/ai/chat/stream", h.aiChatStream)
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
