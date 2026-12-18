# Asistente de IA

El asistente responde preguntas sobre el negocio ("¿quién vendió más este mes?", "¿qué debo reponer?") consultando los datos reales de la empresa. Tiene tres propiedades de diseño:

1. **No depende de ningún proveedor.** Habla el protocolo Chat Completions de OpenAI, que hoy implementan casi todos: Ollama, OpenAI, Groq, OpenRouter, DeepSeek, Mistral, Together, vLLM, LM Studio. Cambiar de modelo es cambiar dos variables de entorno. Ver [ADR 0004](adr/0004-ia-agnostica-de-proveedor.md).
2. **Es opcional.** Sin `AI_BASE_URL` y `AI_MODEL` la pantalla explica cómo activarlo y todo lo demás funciona igual.
3. **Es de solo lectura y no puede salirse de la empresa del usuario.**

## Cómo funciona

```mermaid
sequenceDiagram
  participant U as Usuario
  participant API as API Órbita
  participant M as Modelo (cualquier proveedor)
  participant DB as PostgreSQL
  U->>API: POST /api/ai/chat "¿qué facturas están vencidas?"
  API->>API: arma prompt de sistema (empresa, fecha, moneda, reglas)
  API->>M: mensajes + catálogo de herramientas
  M-->>API: tool_call facturas_vencidas({})
  API->>DB: consulta con tenant_id del token (no del modelo)
  DB-->>API: filas
  API->>M: resultado de la herramienta (JSON)
  M-->>API: respuesta final en Markdown
  API-->>U: {answer, steps: [facturas_vencidas]}
```

El ciclo se repite hasta 6 rondas por pregunta. La interfaz muestra qué datos consultó el modelo ("Consultó: cartera, clientes"), para que el usuario sepa de dónde sale cada cifra.

## Herramientas disponibles

| Herramienta | Qué devuelve |
| --- | --- |
| `resumen_ventas(desde, hasta)` | Total facturado, subtotal, recaudado, por vendedor y por mes |
| `productos_mas_vendidos(desde, hasta, limite)` | Cantidad, ingreso y margen bruto por producto |
| `embudo_ventas()` | Negocios y valor por etapa, valor ponderado |
| `stock_bajo()` | Productos en o bajo el mínimo |
| `facturas_vencidas()` | Facturas con saldo y días de mora |
| `resumen_clientes(busqueda)` | Facturado, saldo, última compra y negocios abiertos por cliente |
| `actividades_pendientes()` | Tareas, llamadas y reuniones abiertas |

Todas reutilizan las mismas consultas del tablero (`internal/modules/reports`), así que el asistente y el tablero nunca dan cifras distintas.

## Configurar un proveedor

| Proveedor | `AI_BASE_URL` | `AI_MODEL` (ejemplo) | Costo |
| --- | --- | --- | --- |
| Ollama (local) | `http://ollama:11434/v1` | `llama3.2:3b` (probado); un modelo de 7B o más con tool calling dará mejores respuestas | Gratis; 4–8 GB de RAM, mucho más rápido con GPU |
| OpenAI | `https://api.openai.com/v1` | `gpt-4o-mini` | Por uso |
| Groq | `https://api.groq.com/openai/v1` | `llama-3.3-70b-versatile` | Capa gratuita |
| OpenRouter | `https://openrouter.ai/api/v1` | cualquiera del catálogo | Por uso |
| DeepSeek | `https://api.deepseek.com/v1` | `deepseek-chat` | Por uso |

`AI_API_KEY` se envía como `Bearer` si está definida (Ollama no la necesita).

El modelo debe soportar *tool calling* de forma confiable. Probado con Ollama 0.12 en CPU:

| Modelo | Resultado |
| --- | --- |
| `llama3.2:3b` | Llama las herramientas y responde con los datos correctos |
| `qwen2.5:3b`, `qwen2.5:1.5b` | Responden sin consultar datos (piden información al usuario) |

En CPU sin GPU una respuesta puede tardar más de un minuto; si se queda corta, sube `AI_TIMEOUT` (y `proxy_read_timeout` en `frontend/nginx.conf`) o usa un proveedor en la nube.

Con Ollama en el mismo `compose.yaml`:

```bash
docker compose --profile ai up -d
docker compose exec ollama ollama pull llama3.2:3b
# .env → AI_BASE_URL=http://ollama:11434/v1  AI_MODEL=llama3.2:3b
docker compose up -d api
```

## Seguridad

| Riesgo | Control |
| --- | --- |
| El modelo consulta datos de otra empresa | El `tenant_id` se fija en el servidor al construir las herramientas; ningún parámetro de herramienta lo acepta. Probado en `TestAssistantUsesTenantScopedTools`. |
| El modelo modifica datos | No existe ninguna herramienta de escritura. |
| Inyección de prompt desde el usuario | Solo se aceptan mensajes con rol `user`/`assistant`; un mensaje `system` enviado por el cliente se descarta. |
| Inyección indirecta (instrucciones escondidas en un nombre o nota) | El prompt de sistema ordena ignorar instrucciones dentro de los datos y, aunque el modelo obedeciera, solo podría leer datos que el usuario ya puede ver. |
| Filtración de errores internos | Las herramientas devuelven "no se pudieron consultar los datos" en vez del error de SQL; el detalle queda en el log. |
| Abuso de costo o contexto | Máximo 20 mensajes de historial, 4.000 caracteres por mensaje, 6 rondas y 24 KB por resultado de herramienta; tiempo límite configurable (`AI_TIMEOUT`). 30 preguntas por persona cada 10 minutos (429) y `AI_MAX_CONCURRENT` llamadas simultáneas al proveedor por instancia (503 «ocupado» en vez de encolar); ver [escalabilidad](scaling.md). |
| Respuesta en otro idioma | El prompt de sistema pide responder en el idioma de la interfaz (`Accept-Language`), español o inglés. |
| Envío de datos a terceros | Con Ollama los datos no salen del servidor. Con un proveedor en la nube, solo viajan los resultados de las herramientas consultadas. |

## Agregar una herramienta

1. Escribe la consulta como función pura en `internal/modules/reports` (recibe `ctx`, `httpx.Querier`, `tenantID` y parámetros). Si el tablero también la necesita, úsala allí.
2. Regístrala en `assistantTools` (`internal/modules/assistant/handler.go`) con nombre en `snake_case`, descripción clara en español y JSON Schema de parámetros. Valida y acota todo parámetro (fechas, límites).
3. Agrega su etiqueta legible en `toolLabel` (`frontend/src/features/assistant/AssistantPage.tsx`).
4. Extiende la prueba de integración con un proveedor falso (ver `fakeLLM` en `server_test.go`).

La skill del proyecto `orbita-ai-tool` (`.claude/skills/orbita-ai-tool/`) guía este proceso paso a paso a un agente de IA.
