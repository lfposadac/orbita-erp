# Órbita: ERP + CRM para pymes

[![CI](https://github.com/lfposadac/orbita-erp/actions/workflows/ci.yml/badge.svg)](https://github.com/lfposadac/orbita-erp/actions/workflows/ci.yml)
[![CodeQL](https://github.com/lfposadac/orbita-erp/actions/workflows/codeql.yml/badge.svg)](https://github.com/lfposadac/orbita-erp/actions/workflows/codeql.yml)
[![Versión](https://img.shields.io/github/v/tag/lfposadac/orbita-erp?label=versi%C3%B3n)](CHANGELOG.md)
[![Go](https://img.shields.io/github/go-mod/go-version/lfposadac/orbita-erp?filename=backend%2Fgo.mod)](backend/go.mod)
[![Demo](https://img.shields.io/badge/demo-en%20vivo-7c3aed)](https://lfposadac.github.io/orbita-erp/)

> **In English:** Órbita is a multi-tenant ERP + CRM for small businesses: a modular Go monolith on PostgreSQL, a React/TypeScript web app and an Expo (React Native) app sharing a client generated from an OpenAPI contract, plus a provider-agnostic AI assistant with read-only, tenant-scoped tools and streamed answers, purchasing with weighted average cost, and Colombian DIAN e-invoicing preparation (numbering resolutions, SHA-384 CUFE checked against the official example, UBL 2.1 XML and QR; signing and submission go through a pluggable authorized provider). It ships with integration, unit, contract and Playwright end-to-end tests, SAST and dependency scanning in CI, MFA, and SOC 2 / ISO 27001-oriented controls. **[Live demo](https://lfposadac.github.io/orbita-erp/)** (demo@orbita.dev / demo-orbita-2026) · UI in English or Spanish, following your browser.

Órbita reúne en una sola aplicación lo que una pyme comercial necesita para vender: clientes, pipeline, cotizaciones, pedidos, facturas, cartera e inventario. Además trae un asistente de IA que responde preguntas sobre el negocio con los datos reales de la empresa, **con el modelo que tú elijas**: local y gratuito con Ollama, o cualquier proveedor compatible con la API de OpenAI.

Es multiempresa (SaaS) desde el diseño, se despliega con un solo `docker compose up` y no depende de ningún proveedor de IA para funcionar. Tiene cliente web (React) y app móvil (React Native con Expo), ambos **en español e inglés** según el idioma del navegador o del teléfono.

## Demo en vivo

- **Web (React):** [lfposadac.github.io/orbita-erp](https://lfposadac.github.io/orbita-erp/)
- **App (Expo exportada a web):** [lfposadac.github.io/orbita-erp/app/](https://lfposadac.github.io/orbita-erp/app/)

Ambas usan la API Go real en Render. Entra con **demo@orbita.dev** / **demo-orbita-2026** (ya vienen escritos). Se abren en el idioma de tu navegador; el selector ES/EN lo cambia.

- El servidor es del plan gratuito: si nadie lo ha usado en los últimos 15 minutos tarda cerca de un minuto en despertar. La pantalla de inicio lo avisa.
- Los datos se recrean cada vez que el servidor arranca, así que puedes crear, convertir y facturar sin miedo.
- La misma app corre en el teléfono con Expo Go (`cd mobile && npx expo start`).

![Cotización, pedido, factura y pago parcial en la demo](docs/screenshots/flujo-venta.gif)

*Cotización → pedido → factura → pago parcial, sin volver a digitar nada. Es el mismo recorrido que prueba Playwright en cada cambio.*

![Tablero principal](docs/screenshots/dashboard.png)

## Qué hace

| Módulo | Funcionalidad |
| --- | --- |
| **CRM** | Contactos (empresas y personas), pipeline kanban con arrastrar y soltar, probabilidad por etapa, actividades (llamadas, reuniones, tareas, notas) |
| **Ventas** | Cotización → pedido → factura sin volver a digitar, numeración consecutiva por empresa, descuentos e IVA por línea, pagos parciales, cartera vencida, impresión/PDF |
| **Facturación electrónica DIAN** | Resoluciones de numeración con alertas, CUFE (SHA-384), XML UBL 2.1 del anexo 1.9, código QR y representación gráfica; la firma y el envío van por un proveedor tecnológico conectable |
| **Compras** | Órdenes de compra a proveedores, recepción parcial o total que suma inventario y recalcula el costo promedio ponderado |
| **Inventario** | Catálogo con costo y margen, stock que se descuenta al confirmar pedidos, ajustes con motivo, kardex de movimientos, alertas de stock mínimo |
| **Análisis** | Tablero con ventas por mes, cartera, pipeline ponderado, tasa de cierre, productos más vendidos |
| **Asistente IA** | Preguntas en lenguaje natural ("¿qué facturas están vencidas?"), respondidas con herramientas de solo lectura sobre los datos de la empresa |
| **Administración** | Usuarios con roles (dueño, admin, ventas, solo lectura), configuración de moneda e IVA, registro de auditoría |
| **Seguridad y privacidad** | Verificación en dos pasos (TOTP), política de contraseñas, bitácora inmutable, consentimientos versionados, exportar y eliminar datos, sin cookies ni rastreadores |

> Órbita **prepara** la factura electrónica (número, CUFE, XML y QR), pero la firma y la transmisión a la DIAN las hace un proveedor tecnológico autorizado, que todavía no está conectado: **sin él, las facturas no tienen validez fiscal**. Detalle en [docs/einvoicing.md](docs/einvoicing.md).

<table>
  <tr>
    <td width="33%"><img src="docs/screenshots/movil-login.png" alt="App móvil: inicio de sesión"></td>
    <td width="33%"><img src="docs/screenshots/movil-tablero.png" alt="App móvil: tablero"></td>
    <td width="33%"><img src="docs/screenshots/movil-factura.png" alt="App móvil: factura vencida con pago pendiente"></td>
  </tr>
</table>

<table>
  <tr>
    <td><img src="docs/screenshots/pipeline.png" alt="Pipeline comercial"></td>
    <td><img src="docs/screenshots/factura.png" alt="Factura con pago parcial"></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/inventario.png" alt="Inventario"></td>
    <td><img src="docs/screenshots/contacts-en.png" alt="Contactos en inglés, con paginación"></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/busqueda.png" alt="Paleta de comandos con Ctrl+K"></td>
    <td><img src="docs/screenshots/asistente.png" alt="Asistente de IA"></td>
  </tr>
</table>

## Stack

- **Backend:** Go 1.26, [chi](https://github.com/go-chi/chi), [pgx](https://github.com/jackc/pgx), PostgreSQL 16, JWT + refresh tokens rotativos, bcrypt
- **Frontend web:** React 19, TypeScript, Vite, TanStack Query, React Router; CSS propio sin framework; i18n propia (es/en)
- **App móvil:** React Native 0.88 con Expo SDK 58, Expo Router, TanStack Query, SecureStore para la sesión, expo-localization; también se exporta a web
- **IA:** cliente propio para la API Chat Completions de OpenAI (funciona con Ollama, OpenAI, Groq, OpenRouter, DeepSeek, Mistral, vLLM, LM Studio…)
- **Infra:** Docker multi-stage (imagen distroless sin shell, usuario no root), nginx sin privilegios, GitHub Actions

## Inicio rápido

### Con Docker (recomendado)

```bash
git clone https://github.com/lfposadac/orbita-erp.git && cd orbita-erp
cp .env.example .env
# edita .env: POSTGRES_PASSWORD y JWT_SECRET (openssl rand -base64 48)
docker compose up -d --build
docker compose run --rm api /seed      # opcional: empresa demo con 6 meses de datos
```

Abre <http://localhost:8080> y entra con **demo@orbita.dev** / **demo-orbita-2026**.

Para activar el asistente con un modelo local y gratuito:

```bash
docker compose --profile ai up -d
docker compose exec ollama ollama pull llama3.2:3b
# en .env: AI_BASE_URL=http://ollama:11434/v1 y AI_MODEL=llama3.2:3b
docker compose up -d api
```

### En modo desarrollo

```bash
make db      # PostgreSQL en Docker
make seed    # datos demo
make api     # API en :8080
make web     # frontend en :5173 con recarga en caliente
make test    # pruebas unitarias e integración
make mobile  # app Expo: escanea el QR con Expo Go o presiona "w" para web
```

Más detalle en [docs/development.md](docs/development.md).

## Arquitectura en una imagen

```mermaid
flowchart LR
  B[Navegador<br/>React SPA] -->|/api + access token| N[nginx]
  X[App Expo<br/>iOS, Android y web] -->|HTTPS + access token| API
  N --> API
  subgraph API[API Go: monolito modular]
    direction TB
    S[server: router, auth, roles] --> M1[identity] & M2[crm] & M3[inventory] & M4[sales] & M7[purchases] & M8[einvoicing] & M5[reports] & M6[assistant]
    M4 --> M3
    M7 --> M3
    M6 --> M5
  end
  API --> P[(PostgreSQL)]
  M6 -.->|API compatible OpenAI| L[Ollama / OpenAI / Groq / ...]
  M8 -.->|interfaz Provider| D[Proveedor tecnológico DIAN]
```

Monolito modular: cada módulo de negocio es un paquete Go con sus rutas, validaciones y consultas; la plataforma compartida (`internal/platform`) resuelve auth, base de datos, errores y aislamiento entre empresas. Detalle completo en [docs/architecture.md](docs/architecture.md) y las decisiones en [docs/adr/](docs/adr/).

## Calidad y pruebas

Cada cambio pasa por el CI antes de llegar a `main`:

| Capa | Qué se prueba |
| --- | --- |
| **Reglas de negocio (Go)** | Tablas de casos para el ciclo cotización → pedido → factura, pagos, validaciones e inventario, sin base de datos |
| **Integración (Go + PostgreSQL real)** | Cada endpoint, aislamiento entre empresas, IDOR, concurrencia de inventario y de numeración DIAN, con `-race` |
| **Facturación electrónica** | CUFE contra el ejemplo oficial del anexo, dígito de verificación, XML bien formado y proveedor falso con `testify/mock` |
| **Contrato** | `docs/openapi.yaml` contra el router de Go; los tipos de la web y la app se generan desde ahí |
| **Asistente de IA** | Modelo falso que intenta saltar a otra empresa o borrar datos: las herramientas solo ven la empresa de la sesión |
| **Clientes (Vitest)** | Renovación de tokens con una sola petición en vuelo, sesión, idiomas |
| **Punta a punta (Playwright)** | Venta, compra y factura electrónica completas en Chromium contra `docker compose` |
| **Seguridad** | gosec, govulncheck, CodeQL, npm audit, gitleaks y SBOM CycloneDX |

## Seguridad

La seguridad no es una capa al final, está en el diseño:

- **Aislamiento entre empresas** en cada consulta, y verificación de que todo ID referenciado (cliente, producto, etapa…) pertenezca a la misma empresa, para evitar IDOR. Hay pruebas que intentan cruzar datos entre empresas.
- **Inventario sin sobreventa:** bloqueo de filas en PostgreSQL; una prueba lanza 10 pedidos simultáneos sobre 5 unidades y verifica que solo 5 pasen.
- **Dinero exacto:** los importes los calcula PostgreSQL con `numeric` en columnas generadas, no con `float`.
- **Sesiones con access token + refresh token:** JWT de 15 minutos solo en memoria y refresh token opaco que rota en cada uso; si alguien reutiliza uno viejo se revoca la sesión entera. Cerrar sesión la revoca en el servidor. bcrypt costo 12; el rol y el estado del usuario se releen en cada petición.
- **Asistente de IA de solo lectura**, con el tenant fijado por el servidor (el modelo nunca elige de qué empresa consulta) y defensas contra inyección de prompts.
- Rate limiting por IP real (no falsificable con cabeceras) y por cuenta, cabeceras de seguridad, CSP estricta y anti-clickjacking en web y app, límite de tamaño de peticiones, errores sin detalles internos, auditoría de cambios.
- CI con `gosec` (SAST), `govulncheck`, `npm audit`, fuzzing de Go, DAST con OWASP ZAP y pruebas con detector de condiciones de carrera.

Modelo de amenazas (STRIDE), controles y limitaciones conocidas: [docs/security.md](docs/security.md).

## Documentación

| Documento | Contenido |
| --- | --- |
| [Arquitectura](docs/architecture.md) | Módulos, flujo de una petición, principios SOLID aplicados, i18n, modelo de datos, multiempresa |
| [Frontend](docs/frontend.md) | Patrones de React, sistema de diseño, seguridad en el cliente, accesibilidad, skills usados |
| [API](docs/api.md) | Referencia de endpoints con ejemplos |
| [Facturación electrónica](docs/einvoicing.md) | Qué hace Órbita y qué el proveedor, CUFE, XML, QR, cómo configurar y cómo conectar un proveedor |
| [Asistente de IA](docs/ai-assistant.md) | Cómo funciona, proveedores, cómo agregar herramientas |
| [Seguridad](docs/security.md) | STRIDE, controles, limitaciones y hoja de ruta |
| [Despliegue](docs/deployment.md) | Docker, Render + GitHub Pages, variables de entorno, TLS, respaldos |
| [Observabilidad](docs/observability.md) | Métricas de Prometheus, consultas y alertas sugeridas, logs |
| [Escalabilidad](docs/scaling.md) | Prueba de carga medida y arquitectura para 10, 50, 100, 500 y 1.000 personas |
| [Desarrollo](docs/development.md) | Entorno local, pruebas, convenciones, cómo agregar un módulo |
| [Decisiones (ADR)](docs/adr/) | Por qué se eligió cada pieza importante |
| [Skills para agentes](docs/skills.md) | Skills de IA instaladas en el repo y cómo usarlas |
| [Roadmap](docs/roadmap.md) | Lo que sigue: proveedor tecnológico DIAN y notas crédito, envío por correo, multi-bodega… |

## Trabajar con agentes de IA

El repositorio está preparado para trabajar con Claude Code, Codex, Cursor u otros agentes: [AGENTS.md](AGENTS.md) describe la arquitectura y las reglas del proyecto, y `.claude/skills/` incluye skills de [skills.sh](https://skills.sh) para Go, React, PostgreSQL, seguridad y Docker, más skills propias para agregar módulos y herramientas del asistente. Ver [docs/skills.md](docs/skills.md).

## Autor

**Luis Fernando Posada Cano**, Full Stack Engineer. [LinkedIn](https://www.linkedin.com/in/luis-fernando-posada-cano-202657168/) · [GitHub](https://github.com/lfposadac)
