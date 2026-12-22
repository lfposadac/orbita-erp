# Cambios

Formato basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/); versiones según [SemVer](https://semver.org/lang/es/).

## [Sin publicar]

### Agregado
- Conteo anónimo de uso de la demo (`GET /api/demo/stats`): entradas y visitantes distintos por día, sin cookies ni IPs guardadas, que sobrevive a los reinicios. Migración `006`.
- **Endurecimiento SOC 2 / ISO 27001 / ISO 27002** ([compliance/](docs/compliance/README.md)): declaración de aplicabilidad de los 93 controles, mapeo SOC 2, registro de riesgos, plantillas de políticas y lista de endurecimiento del despliegue.
- **Verificación en dos pasos (TOTP)** con códigos de recuperación, política de la empresa para exigirla a dueños y administradores y secretos cifrados con AES-256-GCM (`DATA_ENCRYPTION_KEY`) ([ADR 0010](docs/adr/0010-mfa-totp.md)).
- Política de contraseñas NIST SP 800-63B, cambio de contraseña y «cerrar las demás sesiones».
- Bitácora inmutable (trigger) con IP y navegador, eventos de seguridad y retención automática (`AUDIT_RETENTION_DAYS`). Migraciones `004` y `005`.
- `APP_ENV=production` valida la configuración al arrancar; cabeceras `Permissions-Policy`, COOP, CORP y HSTS; compose con contenedores de solo lectura, sin capacidades y con límites; PostgreSQL con SCRAM-SHA-256.
- CI: CodeQL, gitleaks, revisión de dependencias, Dependabot, SBOM CycloneDX y `npm audit` de la app.
- Respaldo cifrado y prueba de restauración (`scripts/backup/`).
- **Privacidad y legal** ([ADR 0011](docs/adr/0011-privacidad-y-documentos-legales.md)): política de tratamiento de datos (Ley 1581), términos, reembolsos y cookies en español e inglés; consentimiento expreso versionado con prueba; exportar mis datos y los de la empresa; eliminar usuario y empresa; aviso de almacenamiento sin cookies; [inventario de datos](docs/compliance/data-inventory.md).
- **Accesibilidad**: contraste AA en botones, campos y enlace de salto; alternativa al arrastre en el pipeline; casillas accesibles en la app ([accessibility.md](docs/compliance/accessibility.md)).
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
- En Render, la bitácora y los límites por IP veían la IP del proxy interno (10.x) para todos los visitantes: un atacante podía bloquear el inicio de sesión de todos. Nuevo `CLIENT_IP_HEADER` (`True-Client-IP` en Render).
- La bitácora guardaba nombres de contactos y correos de usuarios: como es inmutable, esos datos personales no se podían suprimir. Ahora guarda solo identificadores.
- Afirmaciones sin respaldo en la interfaz («Sesión segura», proveedores de IA «probados») reemplazadas por descripciones verificables.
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
