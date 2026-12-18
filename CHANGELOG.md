# Cambios

Formato basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/); versiones según [SemVer](https://semver.org/lang/es/).

## [Sin publicar]

### Agregado
- **Sesiones con access token + refresh token** ([ADR 0008](docs/adr/0008-access-y-refresh-tokens.md)): JWT de 15 min con `sid`, refresh token opaco con hash SHA-256, rotación en cada uso, revocación de la familia al detectar reutilización, logout que revoca en el servidor, `POST /auth/refresh` y `POST /auth/logout`. Migración `002_refresh_tokens.sql`.
- **Español e inglés** en web, app y API ([ADR 0009](docs/adr/0009-i18n-msgid.md)): idioma del navegador o del teléfono por defecto, selector ES/EN, errores de la API según `Accept-Language`, asistente que responde en el idioma de la interfaz, verificación automática de traducciones en lint y en pruebas.
- Paginación en todas las listas largas, pestañas en el tablero, la ficha de contacto y Ajustes, columnas del pipeline plegables, botones «Volver» en las pantallas de detalle (web y app).
- Rediseño oscuro con colores planos (violeta y rosado, sin degradados) y esquinas rectas; paleta de comandos (`Ctrl/⌘ + K`); página pública del autor.
- Seguridad del cliente: CSP en el build, anti-clickjacking, Markdown seguro para el asistente, cierre por inactividad y entre pestañas.
- IP real del cliente detrás de proxy (`TRUST_PROXY`, entrada más a la derecha de `X-Forwarded-For`) y límite de intentos fallidos por cuenta.
- Documentación: [frontend.md](docs/frontend.md), [scaling.md](docs/scaling.md) y sección de principios SOLID en la arquitectura.
- Caché del tablero por empresa (30 s, coalescencia, invalidación al escribir) e índice parcial de facturas abiertas: el tablero pasó de 13 a ~7.400 req/s con 265.000 documentos.
- Límites del asistente: 30 preguntas por persona cada 10 minutos y `AI_MAX_CONCURRENT` llamadas simultáneas al proveedor.
- Prueba de carga reproducible en `loadtest/`.
- GitHub Pages publica la web React en la raíz y la app Expo en `/app/`.
- App móvil en React Native con Expo SDK 58 (Expo Router): tablero, clientes, pipeline, ventas con conversión y pagos, productos, asistente y página del autor. Se exporta a web.
- Demo pública: `render.yaml` (API + PostgreSQL en Render) y workflow de GitHub Pages para la app web.
- `DEMO_MODE`: la API recrea la empresa demo en cada arranque. El seed pasó a `internal/demo` para reutilizarlo.
- La API escucha en `PORT` si la plataforma lo define (Render, Railway, Heroku).
- CI: job de la app móvil (lint, typecheck, export web) y acciones de GitHub actualizadas.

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
