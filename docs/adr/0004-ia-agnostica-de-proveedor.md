# 0004. IA a través del protocolo compatible con OpenAI

**Estado:** aceptada

## Contexto

El asistente no debe atar el producto a un proveedor de IA: los precios, la calidad y la disponibilidad cambian, y algunos clientes no aceptarán que sus datos salgan de su servidor.

## Decisión

Un cliente propio y mínimo (`internal/llm`, ~180 líneas, sin SDK) que habla Chat Completions con *tool calling*, el protocolo que implementan Ollama, OpenAI, Groq, OpenRouter, DeepSeek, Mistral, vLLM y LM Studio. El proveedor se elige con `AI_BASE_URL` y `AI_MODEL`. El asistente es opcional.

Las herramientas son de solo lectura y reciben el tenant del servidor, nunca del modelo.

## Alternativas

- **SDK de un proveedor:** más cómodo, pero acopla el código a una empresa.
- **Framework de agentes (LangChain y similares):** muchas dependencias para un ciclo que cabe en una función.
- **Texto a SQL:** más flexible, pero abre la puerta a consultas arbitrarias y a cruzar tenants; las herramientas acotadas son auditables y seguras.

## Consecuencias

- Se puede correr 100 % local y gratis con Ollama.
- Los modelos sin *tool calling* no sirven; se documenta.
- Agregar capacidades al asistente es agregar herramientas, una a una, con pruebas.
