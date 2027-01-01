# Cambios

Formato basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/); versiones según [SemVer](https://semver.org/lang/es/).

## [Sin publicar]

### Cambiado
- **Tema claro para pymes en la web:** fondo claro, tarjetas blancas con esquinas suaves, menú activo en pastilla violeta, insignias redondeadas y sombras mínimas, como los ERP que ya usan las pymes. La paleta la verifica una prueba de contraste (`src/contrast.test.ts`). La app conserva el tema oscuro por ahora.

### Agregado
- **Nota débito:** cobra sobre una factura intereses, gastos o un mayor valor sin cambiarla. Es su propia cuenta por cobrar (pagos, cartera, vencidas y ventas la cuentan) y se emite como `DebitNote` UBL 2.1 (CustomizationID 30, anexo técnico 6.3) con CUDE, consecutivo propio (`ND1`, `ND2`…) y concepto de la tabla 13.2.5. Migración `012`, web, app y demo; [guía](docs/einvoicing.md#nota-débito-electrónica).
- **Nota crédito electrónica DIAN:** la nota crédito de una factura electrónica se emite como `CreditNote` UBL 2.1 (CustomizationID 20) con su CUDE, probado contra el ejemplo oficial del anexo, numeración propia (`NC1`, `NC2`…) bajo bloqueo, concepto de corrección de la tabla 13.2.4 y referencia al CUFE de la factura. PIN del software cifrado como la clave técnica, fuera de la API y de la exportación. Migración `011` y [guía](docs/einvoicing.md#nota-crédito-electrónica).
- **Facturación electrónica DIAN, parte de Órbita** (anexo técnico 1.9): datos fiscales del emisor con dígito de verificación y códigos DANE, resoluciones de numeración con la clave técnica cifrada y alertas de agotamiento y vencimiento, número consecutivo bajo bloqueo, CUFE SHA-384 probado contra el ejemplo oficial, XML UBL 2.1 sin firmar, código QR a la consulta de la DIAN y representación gráfica al imprimir. Interfaz `Provider` para conectar un proveedor tecnológico (`EINVOICE_PROVIDER`, hoy `none`). Pestaña en Ajustes, botón en la factura, CUFE en la app, demo en el ambiente de pruebas. Migración `009`, [ADR 0014](docs/adr/0014-facturacion-electronica-dian.md) y [guía](docs/einvoicing.md).
- **Compras y proveedores:** órdenes de compra (borrador → enviada → recibida parcial o total → anulada) en la web, con recepción por línea que suma inventario, deja el número de la orden en el kardex y recalcula el costo promedio ponderado ([ADR 0013](docs/adr/0013-compras-y-costo-promedio.md)). Migración `008`; la demo trae proveedores y órdenes en cada estado.
- **Pruebas de seguridad en el CI:** fuzzing de Go (validadores, reglas de negocio y streaming de IA) y DAST con OWASP ZAP contra el stack completo, pasivo en la web y activo con sesión en la API.
- La demo cuenta también las aperturas de la pantalla de inicio, no solo los inicios de sesión (anónimo, sin cookies; migración `007`), y su API se mantiene despierta en horario laboral. README con resumen en inglés, GIF del flujo de venta y tabla de pruebas.
- **Métricas de Prometheus** (`METRICS_ADDR`, puerto aparte): peticiones y latencia por ruta, pool de PostgreSQL, y preguntas, herramientas, duración y tokens del asistente. Guía de consultas y alertas en `docs/observability.md`.

### Cambiado
- Una factura que ya es factura electrónica no se puede anular (`409`); ante la DIAN se corrige con una nota crédito.
- Los NIT de los clientes y proveedores de la demo tienen dígitos de verificación válidos.

### Corregido
- Entre las 7 p. m. y la medianoche de Colombia los documentos salían emitidos con la fecha del día siguiente y los reportes del día no los contaban: la base corría en UTC y la API en `America/Bogota`. La sesión de PostgreSQL usa ahora la zona de `TZ`, y el CI corre las pruebas con esa zona.
- Las validaciones de cantidades, precios, descuentos, IVA y ajustes de inventario rechazan NaN e infinitos (encontrado con fuzzing; JSON no los transporta, pero cada capa valida por su cuenta).
- `httpx.Trim` ya no deja un espacio final cuando el corte cae justo después de uno.

## [0.2.0] - 2026-12-22

Seguridad (MFA, SOC 2 / ISO 27001), privacidad y documentos legales, español e inglés, app móvil con Expo, contrato OpenAPI con cliente compartido, asistente en streaming y pruebas en todas las capas.

### Agregado
- Reglas de negocio de ventas, CRM e inventario en funciones puras (`rules.go`) con pruebas unitarias por tabla de casos: ciclo cotización → pedido → factura, validaciones y pagos.
- **Asistente en streaming** (`POST /api/ai/chat/stream`, SSE) en la web y la app, con botón para detener; registro por llamada de herramientas, duración y tokens sin guardar la pregunta; pruebas con un modelo falso que intenta cambiar de empresa.
- **Pruebas de los clientes**: Vitest para la renovación de tokens del cliente compartido, el almacenamiento de la sesión y los idiomas de la web y la app; Playwright recorre cotización → pedido → factura → pago parcial contra docker compose en CI.
- **Contrato OpenAPI** (`docs/openapi.yaml`) verificado contra las rutas de Go, y paquete `@orbita/api-client` (npm workspaces) con los tipos generados y el cliente HTTP que comparten la web y la app ([ADR 0012](docs/adr/0012-contrato-openapi.md)).
- Tablero con las 11 consultas en paralelo (`errgroup`, máximo 4 a la vez) y `BenchmarkBuildDashboard`.
- Pruebas unitarias con testify (`assert`, `require`, `suite`) y mocks con `testify/mock` para `session.Manager`, los handlers de `identity` y el asistente (nueva interfaz `assistant.Chatter`); prueba de arquitectura que hace cumplir las dependencias entre módulos. Skill `golang-stretchr-testify`.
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
- Caché del tablero: un pánico dejaba colgadas para siempre las peticiones de esa empresa; quien esperaba no respetaba la cancelación de su petición; el cálculo no tenía tiempo límite. Ahora corre en su propia goroutine, desligado y con límite de 15 s.
- `statement_timeout` (30 s) e `idle_in_transaction_session_timeout` (60 s) en cada conexión (`DB_STATEMENT_TIMEOUT`); la liberación del lock de migraciones tiene límite propio.
- Un error transitorio de la base al renovar la sesión se reportaba como «sesión inválida» y cerraba la sesión del usuario.
- Los errores del proveedor de IA (con claves o IPs internas) llegaban al cliente; ahora van al log.
- La goroutine de retención se espera al apagar; el limitador ya no recorre todo el mapa en cada petición con más de 10.000 IPs.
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

[Sin publicar]: https://github.com/lfposadac/orbita-erp/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/lfposadac/orbita-erp/releases/tag/v0.2.0
