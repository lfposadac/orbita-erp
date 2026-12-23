package server_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"orbita/internal/platform/config"
	"orbita/internal/platform/metrics"
	"orbita/internal/server"
)

// Con métricas activas, cada petición y cada pregunta al asistente quedan
// medidas, sin ID de empresa ni contenido de la conversación en las etiquetas.
func TestMetricsCoverHTTPAndAssistant(t *testing.T) {
	model := &fakeModel{t: t, route: routeByKeyword("")}
	ai := httptest.NewServer(model)
	defer ai.Close()
	e := setup(t, func(c *config.Config) { c.AIBaseURL, c.AIModel = ai.URL, "fake-model" })

	m := metrics.New()
	m.RegisterPool(e.pool)
	cfg := e.cfg
	e.h = server.New(cfg, e.pool, slog.New(slog.DiscardHandler)).WithMetrics(m).Handler()

	tok := e.newTenant()
	id := e.contact(tok, "Cliente con métricas")
	e.expect(e.do("GET", "/api/contacts/"+id, tok, nil), 200)
	e.expect(e.do("POST", "/api/ai/chat", tok, map[string]any{"messages": []map[string]string{{"role": "user", "content": "¿Cómo va el pipeline?"}}}), 200)

	// El streaming sigue funcionando a través del middleware de métricas.
	req := httptest.NewRequest("POST", "/api/ai/chat/stream", strings.NewReader(`{"messages":[{"role":"user","content":"¿Quiénes son mis clientes?"}]}`))
	req.Header.Set("Authorization", "Bearer "+tok)
	sse := httptest.NewRecorder()
	e.h.ServeHTTP(sse, req)
	require.Equal(t, http.StatusOK, sse.Code)
	assert.True(t, sse.Flushed)
	assert.Contains(t, sse.Body.String(), "event: done")

	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	out := rec.Body.String()

	assert.Contains(t, out, `orbita_http_requests_total{code="2xx",method="GET",route="/api/contacts/{id}"} 1`)
	assert.Contains(t, out, `orbita_ai_calls_total{model="fake-model",outcome="ok",streamed="false"} 1`)
	assert.Contains(t, out, `orbita_ai_calls_total{model="fake-model",outcome="ok",streamed="true"} 1`)
	assert.Contains(t, out, `orbita_ai_tool_calls_total{ok="true",tool="embudo_ventas"} 1`)
	assert.Contains(t, out, `orbita_ai_tokens_total{kind="prompt",model="fake-model"} 1284`) // 321 por ronda × 2 rondas × 2 preguntas
	assert.Contains(t, out, "orbita_db_pool_max_conns")
	assert.NotContains(t, out, id, "el ID del contacto no aparece")
	assert.False(t, strings.Contains(out, "tenant"), "no hay etiqueta de empresa")
}
