---
name: orbita-ai-tool
description: Agrega una herramienta de consulta al asistente de IA de Órbita (backend/internal/modules/assistant). Úsala cuando pidan que el asistente pueda responder un tipo de pregunta nuevo sobre los datos del negocio.
---

# Agregar una herramienta al asistente

Contexto: `docs/ai-assistant.md` y `docs/adr/0004-ia-agnostica-de-proveedor.md`.

## Reglas que no se negocian

- **Solo lectura.** Ninguna herramienta ejecuta INSERT, UPDATE ni DELETE. Si piden acciones de escritura, detente y propón un diseño con confirmación explícita del usuario; no lo implementes como herramienta normal.
- **El tenant lo fija el servidor.** La herramienta recibe `tenantID` por cierre (closure) desde `assistantTools(tenantID)`. Nunca agregues un parámetro de empresa, usuario o tenant al JSON Schema.
- **Parámetros acotados.** Valida fechas (`AAAA-MM-DD`), limita listas (máx. 50) y recorta textos con `httpx.Trim`.
- **Resultados compactos.** Devuelve solo los campos necesarios; el cliente ya trunca a 24 KB, pero menos es mejor para el contexto del modelo.

## Pasos

1. **Consulta reutilizable.** Escribe la función en `backend/internal/modules/reports/reports.go` con la firma `func Nombre(ctx context.Context, q httpx.Querier, tenantID string, …) (T, error)`, filtrando por `tenant_id`. Si el tablero puede usarla, úsala ahí también para que ambos den la misma cifra.
2. **Registro.** En `backend/internal/modules/assistant/handler.go`, dentro de `assistantTools`, agrega un `llm.Tool`:
   - `Name`: `snake_case` en español (`margen_por_cliente`).
   - `Description`: una frase que diga qué devuelve y cuándo usarla; el modelo elige herramientas leyendo esto.
   - `Parameters`: JSON Schema `{"type":"object","properties":{…}}` con descripciones; reutiliza `rangeParams` si son fechas.
   - `Run`: decodifica argumentos con `json.Unmarshal` tolerante, valida, llama a la consulta.
3. **Interfaz.** Agrega la etiqueta legible en `toolLabel` de la web (`frontend/src/features/assistant/AssistantPage.tsx`) y de la app (`mobile/src/app/asistente.tsx`), con su traducción en ambos `en.ts`, y si aplica una sugerencia en `suggestions`.
4. **Prueba.** Agrega una pregunta de ejemplo a la tabla de `TestAssistantToolsAlwaysUseSessionTenant` (`internal/server/assistant_test.go`) y su palabra clave a `routeByKeyword`: el modelo falso llamará la herramienta nueva y la prueba verifica que su resultado trae datos propios y nunca de la otra empresa.
5. **Docs.** Agrega la fila en la tabla "Herramientas disponibles" de `docs/ai-assistant.md`.
6. Ejecuta `orbita-pre-merge`.
