# Observabilidad

Órbita deja tres señales: **logs JSON** (stdout), **bitácora de auditoría** (en la base, para personas) y **métricas de Prometheus** (opcionales).

## Métricas

Se activan con `METRICS_ADDR` (por ejemplo `:9090`) y se sirven en `GET /metrics` en **ese puerto, aparte del público**. En Docker no se publica: Prometheus lo consulta dentro de la red interna. Sin la variable no hay servidor de métricas.

Las etiquetas nunca llevan datos de personas ni de empresas: la ruta va como patrón (`/api/documents/{id}`), las URLs que no existen se agrupan en `unmatched`, los métodos raros en `OTHER` y las herramientas que un modelo invente en `desconocida`. Así la cardinalidad es fija y nadie puede llenar Prometheus pidiendo URLs inventadas.

| Métrica | Tipo | Etiquetas | Qué mide |
| --- | --- | --- | --- |
| `orbita_http_requests_total` | contador | `method`, `route`, `code` (2xx…5xx) | Peticiones atendidas |
| `orbita_http_request_duration_seconds` | histograma | `method`, `route` | Latencia por ruta |
| `orbita_http_requests_in_flight` | gauge | | Peticiones en curso |
| `orbita_db_pool_acquired_conns`, `idle_conns`, `total_conns`, `max_conns` | gauge | | Estado del pool de PostgreSQL |
| `orbita_db_pool_acquires_total`, `empty_acquires_total`, `acquire_wait_seconds_total` | contador | | Presión sobre el pool (esperas por conexión libre) |
| `orbita_ai_calls_total` | contador | `model`, `outcome`, `streamed` | Preguntas al asistente y su resultado (`ok`, `no_answer`, `provider_error`, `timeout`, `canceled`) |
| `orbita_ai_call_duration_seconds` | histograma | `model`, `streamed` | Duración de cada pregunta (todas las rondas) |
| `orbita_ai_tokens_total` | contador | `model`, `kind` (`prompt`, `completion`) | Tokens informados por el proveedor: base del costo |
| `orbita_ai_tool_calls_total` | contador | `tool`, `ok` | Herramientas que pidió el modelo |
| `orbita_ai_tool_duration_seconds` | histograma | `tool` | Duración de cada consulta del asistente |
| `go_*`, `process_*` | varios | | Runtime de Go y proceso |

El detalle por empresa o por usuario de cada pregunta al asistente está en los logs (`ai chat`, `ai tool`; ver [asistente](ai-assistant.md#registro-por-llamada)), no en las métricas.

### Consultas útiles

```promql
# Latencia p95 por ruta (5 min)
histogram_quantile(0.95, sum by (le, route) (rate(orbita_http_request_duration_seconds_bucket[5m])))

# Tasa de errores 5xx
sum(rate(orbita_http_requests_total{code="5xx"}[5m])) / sum(rate(orbita_http_requests_total[5m]))

# Pool de PostgreSQL saturado: pedidos que esperaron conexión
rate(orbita_db_pool_empty_acquires_total[5m])

# Tokens del asistente por hora y modelo (costo)
sum by (model, kind) (increase(orbita_ai_tokens_total[1h]))

# Preguntas al asistente que fallan por el proveedor
sum(rate(orbita_ai_calls_total{outcome=~"provider_error|timeout"}[15m]))
```

### Alertas sugeridas

| Alerta | Condición | Por qué |
| --- | --- | --- |
| Errores del servidor | 5xx > 2 % durante 10 min | Algo falla para muchos usuarios |
| Latencia | p95 > 1 s en rutas que no son `/api/ai/*` durante 10 min | La base o el pool se están quedando cortos |
| Pool agotado | `empty_acquires_total` crece de forma sostenida | Subir `max_conns` o revisar consultas lentas ([escalabilidad](scaling.md)) |
| Proveedor de IA caído | `provider_error` + `timeout` > 50 % de las preguntas durante 15 min | Revisar la clave, la cuota o cambiar de proveedor |

## Logs

JSON en stdout con `request_id` para seguir una petición entre líneas, nivel `warn` para eventos de seguridad (bloqueos, MFA fallido, reutilización de refresh token) y sin datos personales: solo identificadores.
