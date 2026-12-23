// Package metrics expone métricas de Prometheus de la API: peticiones HTTP,
// pool de PostgreSQL y uso del asistente de IA (llamadas, herramientas,
// duración y tokens).
//
// Las etiquetas nunca llevan datos de usuarios ni de empresas: la ruta va
// como patrón (/api/documents/{id}), no como URL, y no hay etiqueta de tenant.
// Así la cardinalidad es fija y las métricas no son un dato personal.
//
// Se sirven en un puerto aparte (METRICS_ADDR), nunca en el público.
package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const namespace = "orbita"

// Metrics agrupa los colectores de la API. Usa su propio registro (no el
// global) para poder crear varios en pruebas y en el modo demo.
type Metrics struct {
	reg *prometheus.Registry

	httpRequests *prometheus.CounterVec
	httpDuration *prometheus.HistogramVec
	httpInFlight prometheus.Gauge

	aiCalls        *prometheus.CounterVec
	aiDuration     *prometheus.HistogramVec
	aiTokens       *prometheus.CounterVec
	aiTools        *prometheus.CounterVec
	aiToolDuration *prometheus.HistogramVec
}

func New() *Metrics {
	m := &Metrics{
		reg: prometheus.NewRegistry(),
		httpRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Name: "http_requests_total",
			Help: "Peticiones HTTP atendidas, por método, patrón de ruta y clase de estado.",
		}, []string{"method", "route", "code"}),
		httpDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace, Name: "http_request_duration_seconds",
			Help:    "Duración de las peticiones HTTP, por método y patrón de ruta.",
			Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10, 30},
		}, []string{"method", "route"}),
		httpInFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: namespace, Name: "http_requests_in_flight",
			Help: "Peticiones HTTP en curso.",
		}),
		aiCalls: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Name: "ai_calls_total",
			Help: "Preguntas al asistente, por modelo, resultado y si fueron en streaming.",
		}, []string{"model", "outcome", "streamed"}),
		aiDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace, Name: "ai_call_duration_seconds",
			Help:    "Duración de una pregunta al asistente (todas las rondas).",
			Buckets: []float64{.5, 1, 2, 4, 8, 15, 30, 60, 120, 180},
		}, []string{"model", "streamed"}),
		aiTokens: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Name: "ai_tokens_total",
			Help: "Tokens informados por el proveedor de IA, por modelo y tipo (prompt o completion).",
		}, []string{"model", "kind"}),
		aiTools: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Name: "ai_tool_calls_total",
			Help: "Herramientas que pidió el modelo, por nombre y si funcionaron.",
		}, []string{"tool", "ok"}),
		aiToolDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace, Name: "ai_tool_duration_seconds",
			Help:    "Duración de cada herramienta del asistente (consulta a la base).",
			Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 2.5},
		}, []string{"tool"}),
	}
	m.reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		m.httpRequests, m.httpDuration, m.httpInFlight,
		m.aiCalls, m.aiDuration, m.aiTokens, m.aiTools, m.aiToolDuration,
	)
	return m
}

// Handler sirve las métricas en el formato de Prometheus.
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.reg, promhttp.HandlerOpts{Registry: m.reg})
}

// Middleware mide cada petición. Va como primer middleware del router chi:
// el patrón de ruta se lee al terminar, cuando chi ya lo resolvió. Las rutas
// que no existen comparten la etiqueta "unmatched" para que nadie pueda crear
// series nuevas pidiendo URLs inventadas.
func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		m.httpInFlight.Inc()
		defer m.httpInFlight.Dec()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)

		route := "unmatched"
		if rc := chi.RouteContext(r.Context()); rc != nil && rc.RoutePattern() != "" {
			route = rc.RoutePattern()
		}
		status := ww.Status()
		if status == 0 {
			status = http.StatusOK
		}
		method := normalizeMethod(r.Method)
		m.httpRequests.WithLabelValues(method, route, strconv.Itoa(status/100)+"xx").Inc()
		m.httpDuration.WithLabelValues(method, route).Observe(time.Since(start).Seconds())
	})
}

// normalizeMethod evita que métodos inventados creen series nuevas.
func normalizeMethod(m string) string {
	switch m {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions, http.MethodHead:
		return m
	default:
		return "OTHER"
	}
}

// RegisterPool publica el estado del pool de conexiones a PostgreSQL.
func (m *Metrics) RegisterPool(pool *pgxpool.Pool) {
	gauge := func(name, help string, f func(*pgxpool.Stat) float64) prometheus.Collector {
		return prometheus.NewGaugeFunc(prometheus.GaugeOpts{Namespace: namespace, Subsystem: "db_pool", Name: name, Help: help},
			func() float64 { return f(pool.Stat()) })
	}
	counter := func(name, help string, f func(*pgxpool.Stat) float64) prometheus.Collector {
		return prometheus.NewCounterFunc(prometheus.CounterOpts{Namespace: namespace, Subsystem: "db_pool", Name: name, Help: help},
			func() float64 { return f(pool.Stat()) })
	}
	m.reg.MustRegister(
		gauge("acquired_conns", "Conexiones en uso.", func(s *pgxpool.Stat) float64 { return float64(s.AcquiredConns()) }),
		gauge("idle_conns", "Conexiones libres.", func(s *pgxpool.Stat) float64 { return float64(s.IdleConns()) }),
		gauge("total_conns", "Conexiones abiertas.", func(s *pgxpool.Stat) float64 { return float64(s.TotalConns()) }),
		gauge("max_conns", "Máximo de conexiones del pool.", func(s *pgxpool.Stat) float64 { return float64(s.MaxConns()) }),
		counter("acquires_total", "Conexiones pedidas al pool.", func(s *pgxpool.Stat) float64 { return float64(s.AcquireCount()) }),
		counter("empty_acquires_total", "Pedidos que tuvieron que esperar una conexión libre.", func(s *pgxpool.Stat) float64 { return float64(s.EmptyAcquireCount()) }),
		counter("acquire_wait_seconds_total", "Tiempo total esperando conexión.", func(s *pgxpool.Stat) float64 { return s.AcquireDuration().Seconds() }),
	)
}

// AICall registra una pregunta al asistente.
func (m *Metrics) AICall(model, outcome string, streamed bool, d time.Duration, promptTokens, completionTokens int) {
	s := strconv.FormatBool(streamed)
	m.aiCalls.WithLabelValues(model, outcome, s).Inc()
	m.aiDuration.WithLabelValues(model, s).Observe(d.Seconds())
	if promptTokens > 0 {
		m.aiTokens.WithLabelValues(model, "prompt").Add(float64(promptTokens))
	}
	if completionTokens > 0 {
		m.aiTokens.WithLabelValues(model, "completion").Add(float64(completionTokens))
	}
}

// AITool registra una herramienta usada por el asistente. Solo se aceptan los
// nombres que el servidor ofreció: un modelo que invente herramientas cae en
// "desconocida" y no crea series nuevas.
func (m *Metrics) AITool(tool string, known, ok bool, d time.Duration) {
	if !known {
		tool = "desconocida"
	}
	m.aiTools.WithLabelValues(tool, strconv.FormatBool(ok)).Inc()
	m.aiToolDuration.WithLabelValues(tool).Observe(d.Seconds())
}
