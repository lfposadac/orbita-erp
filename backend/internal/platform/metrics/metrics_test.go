package metrics

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func router(m *Metrics) http.Handler {
	r := chi.NewRouter()
	r.Use(m.Middleware)
	r.Get("/api/documents/{id}", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	r.Get("/api/health", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	r.Get("/api/stream", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: 1\n\n"))
		// El asistente usa http.ResponseController: el envoltorio debe dejar vaciar el búfer.
		if err := http.NewResponseController(w).Flush(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	return r
}

func serve(h http.Handler, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestMiddlewareLabelsByRoutePatternNotURL(t *testing.T) {
	m := New()
	h := router(m)
	serve(h, "GET", "/api/documents/7f1c6e0a-0000-4000-8000-000000000001")
	serve(h, "GET", "/api/documents/7f1c6e0a-0000-4000-8000-000000000002")
	serve(h, "GET", "/api/health")

	assert.InDelta(t, 2, testutil.ToFloat64(m.httpRequests.WithLabelValues("GET", "/api/documents/{id}", "4xx")), 0)
	assert.InDelta(t, 1, testutil.ToFloat64(m.httpRequests.WithLabelValues("GET", "/api/health", "2xx")), 0)
	assert.Equal(t, 2, testutil.CollectAndCount(m.httpRequests), "una serie por ruta y estado, no por URL")
}

func TestMiddlewareGroupsUnknownRoutesAndMethods(t *testing.T) {
	m := New()
	h := router(m)
	for i := range 50 {
		serve(h, "GET", "/no/existe/"+strings.Repeat("x", i))
	}
	serve(h, "BREW", "/api/health")

	assert.InDelta(t, 50, testutil.ToFloat64(m.httpRequests.WithLabelValues("GET", "unmatched", "4xx")), 0)
	assert.Equal(t, 2, testutil.CollectAndCount(m.httpRequests), "URLs y métodos inventados no crean series")
}

func TestMiddlewareKeepsStreamingWorking(t *testing.T) {
	m := New()
	rec := serve(router(m), "GET", "/api/stream")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.True(t, rec.Flushed)
	assert.Equal(t, "data: 1\n\n", rec.Body.String())
}

func TestAIMetricsHaveBoundedLabels(t *testing.T) {
	m := New()
	m.AICall("llama3.2", "ok", true, 2*time.Second, 500, 40)
	m.AICall("llama3.2", "provider_error", false, time.Second, 0, 0)
	m.AITool("resumen_ventas", true, true, 30*time.Millisecond)
	m.AITool("borrar_todo_tenant_123", false, false, time.Millisecond)
	m.AITool("otra_inventada", false, false, time.Millisecond)

	assert.InDelta(t, 500, testutil.ToFloat64(m.aiTokens.WithLabelValues("llama3.2", "prompt")), 0)
	assert.InDelta(t, 40, testutil.ToFloat64(m.aiTokens.WithLabelValues("llama3.2", "completion")), 0)
	assert.InDelta(t, 2, testutil.ToFloat64(m.aiTools.WithLabelValues("desconocida", "false")), 0, "herramientas inventadas por el modelo comparten serie")
	assert.Equal(t, 2, testutil.CollectAndCount(m.aiTools))
}

func TestHandlerExposesPrometheusFormat(t *testing.T) {
	m := New()
	serve(router(m), "GET", "/api/health")
	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	body, _ := io.ReadAll(rec.Body)
	assert.Contains(t, string(body), `orbita_http_requests_total{code="2xx",method="GET",route="/api/health"} 1`)
	assert.Contains(t, string(body), "go_goroutines")
}
