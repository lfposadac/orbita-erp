# Cambios

Formato basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/); versiones según [SemVer](https://semver.org/lang/es/).

## [Sin publicar]

### Corregido
- nginx enviaba sin cabeceras de seguridad las páginas del SPA (un `add_header` por location anulaba los heredados).
- nginx respondía 502 al recrear el contenedor de la API (resolvía su IP solo al arrancar).
- `docker compose run --rm api /seed` iniciaba la API en vez del seed.

### Verificado
- Stack completo en Docker (PostgreSQL, API distroless, nginx) y asistente con Ollama 0.12 + `llama3.2:3b`.

## [0.1.0] - 2026-12-18

Primera versión.

### Agregado
- Multiempresa con registro, roles (dueño, admin, ventas, solo lectura) y auditoría.
- CRM: contactos, pipeline kanban con probabilidad por etapa, actividades.
- Ventas: cotización → pedido → factura, pagos parciales, cartera vencida, impresión.
- Inventario: productos, kardex, ajustes con motivo, alertas de stock mínimo, sin sobreventa bajo concurrencia.
- Tablero con ventas por mes, cartera, pipeline ponderado y productos más vendidos.
- Asistente de IA agnóstico de proveedor (Ollama, OpenAI, Groq, OpenRouter…) con herramientas de solo lectura.
- Docker Compose, CI con pruebas de integración, gosec y govulncheck.
- Documentación de arquitectura, API, seguridad, despliegue y ADRs; skills para agentes de IA.
