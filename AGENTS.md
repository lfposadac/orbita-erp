# AGENTS.md

Guía para agentes de IA (Claude Code, Codex, Cursor…) que trabajan en este repositorio. Las personas pueden leerla también: es el resumen más corto de cómo está hecho Órbita.

## Qué es

ERP + CRM multiempresa para pymes. Backend Go 1.26 + PostgreSQL 16; frontend React 19 + TypeScript + Vite. Asistente de IA opcional y agnóstico de proveedor. Interfaz y mensajes al usuario en español; código e identificadores en inglés.

## Mapa

| Ruta | Contenido |
| --- | --- |
| `backend/internal/platform/` | auth (JWT, bcrypt, roles), config, database (pool + migraciones embebidas), httpx (errores, validación, `EnsureOwned`, middleware) |
| `backend/internal/modules/<m>/` | Un paquete por módulo: `module.go` (Handler + Routes) y `handler.go` |
| `backend/internal/server/` | Router, autenticación, `writeGuard`, montaje de módulos; pruebas de integración |
| `backend/internal/llm/` | Cliente Chat Completions compatible con OpenAI |
| `backend/internal/modules/einvoicing/` | Facturación electrónica DIAN: CUFE (`dian.go`), XML UBL 2.1 (`ubl.go`), reglas, interfaz `Provider`. Lee `docs/einvoicing.md` antes de tocarlo |
| `backend/internal/platform/metrics/` | Métricas de Prometheus (`METRICS_ADDR`): HTTP, pool y asistente, con etiquetas de cardinalidad fija |
| `backend/cmd/api`, `backend/cmd/seed` | Servidor y datos demo |
| `frontend/src/features/<dominio>/` | Pantallas |
| `docs/openapi.yaml` | Contrato de la API (OpenAPI 3.1). `TestOpenAPIMatchesRoutes` lo compara con el router |
| `packages/api-client/` | `@orbita/api-client`: tipos generados desde el contrato y cliente HTTP con la renovación de tokens, compartido por web y app |
| `frontend/src/lib/` | Configuración del cliente API, sesión, formato |
| `mobile/` | App Expo (Expo Router en `src/app/`). Lee `mobile/AGENTS.md` antes de tocarla: Expo cambia entre SDKs |
| `backend/internal/demo/` | Empresa demo; `DEMO_MODE=true` la recrea al arrancar la API |
| `render.yaml`, `.github/workflows/pages.yml` | Demo pública: API en Render, app web en GitHub Pages |
| `docs/` | Arquitectura, API, seguridad, IA, despliegue, ADRs |
| `docs/compliance/` | SOC 2, ISO 27001/27002, riesgos, políticas, privacidad y accesibilidad |
| `frontend/src/legal/` | Documentos legales (es/en) y su versión, que debe coincidir con `backend/internal/platform/legal` |
| `scripts/backup/` | Respaldo cifrado y prueba de restauración |

## Comandos

```bash
make db && make seed      # PostgreSQL local + datos demo
make api                  # :8080
make web                  # :5173
make mobile               # app Expo (Expo Go o web)
make test                 # integración contra PostgreSQL real, con -race
make lint                 # gofmt, vet, eslint, tsc
make test-web             # Vitest (cliente de la API, web, app)
make e2e                  # Playwright contra docker compose
make security             # gosec, govulncheck, npm audit
make api-types            # regenera los tipos desde docs/openapi.yaml
```

## Reglas que no se rompen

1. **Multi-tenant:** toda consulta filtra por `tenant_id` del `httpx.Principal(r)`. Nunca se acepta un tenant desde el cuerpo, la URL ni el modelo de IA.
2. **IDOR:** todo ID del cliente que se guarde como referencia pasa por `httpx.EnsureOwned`.
3. **Dinero:** `numeric` en PostgreSQL; los totales los calcula la base (columnas generadas). El cliente nunca envía totales.
4. **Stock:** solo cambia por movimientos (`inventory.MoveStock`, ajustes) dentro de transacciones con `FOR UPDATE`.
5. **Migraciones:** archivo nuevo numerado; nunca editar uno aplicado.
6. **Errores:** `httpx.Errf(status, "mensaje")` para el usuario; lo demás por `h.Fail`, que no filtra detalles.
7. **Asistente:** herramientas de solo lectura, tenant por cierre, parámetros acotados.
8. **Pruebas:** toda funcionalidad nueva con prueba de integración, incluida una de aislamiento entre empresas. Las unitarias usan testify (`require`/`assert`/`suite`) y `testify/mock` sobre las interfaces existentes; las dependencias entre módulos las verifica `internal/architecture_test.go`. En los clientes, Vitest para la lógica sin pantalla (`*.test.ts`) y Playwright (`frontend/e2e/`) para los flujos completos.
9. **Frontend:** TanStack Query para datos remotos, invalidar claves tras mutar, sin librerías de UI nuevas, accesibilidad básica, listas largas con `Pager`/`usePaged` y los tokens de `styles.css` (tema claro, colores planos, radios `--radius`/`--radius-lg`); `src/contrast.test.ts` verifica el contraste de la paleta.
10. **Idiomas:** todo texto visible pasa por `t('texto en español')` y lleva su entrada en `i18n/en.ts` (web y app); todo mensaje de error de la API, por `httpx.Error`/`Errf` con su traducción en `httpx/i18n.go`. `npm run lint` y `go test` lo verifican.
11. **Sesión:** los clientes nunca guardan el access token fuera de memoria ni hacen `fetch` directo; usan `api`, creado con `@orbita/api-client` (renovación con una sola petición en vuelo).
12. **Privacidad:** nada de cookies, analítica ni SDK de terceros en los clientes; todo lo que se guarde en el navegador se declara en `frontend/src/lib/storage.ts`. La bitácora no guarda datos personales (solo identificadores). Un dato personal nuevo se agrega a `docs/compliance/data-inventory.md` y a la exportación de `/me/export`.
13. **Accesibilidad:** contraste AA (texto 4,5:1, bordes de controles 3:1), todo operable con teclado, imágenes con `alt`, sin depender solo del arrastre o del color.
14. **Seguridad:** un control nuevo o cambiado actualiza `docs/compliance/statement-of-applicability.md`.
15. **Contrato:** una ruta nueva o un cambio de respuesta se refleja en `docs/openapi.yaml` y se regeneran los tipos (`make api-types`). Los tipos de la API no se escriben a mano.
16. **Factura electrónica:** número y CUFE se asignan una sola vez, bajo bloqueo de la resolución; una factura electrónica no se anula (nota crédito). El CUFE se prueba contra el ejemplo oficial del anexo: no cambies su formato sin ese ejemplo en verde.

## Skills

Hay skills en `.claude/skills/` (ver `docs/skills.md`). Úsalas:

- Al agregar un módulo: `orbita-new-module`.
- Al ampliar el asistente: `orbita-ai-tool`.
- Al terminar cualquier cambio: `orbita-pre-merge`.
- Para Go: `golang-security`, `golang-error-handling`, `golang-testing`, `golang-stretchr-testify`, `golang-code-style`.
- Para SQL: `supabase-postgres-best-practices`.
- Para React/UI: `vercel-react-best-practices`, `web-design-guidelines`, `frontend-design`, `webapp-testing`.
- Para Docker: `docker-compose-patterns`. Auditorías: `security-review`.

## Al terminar

Reporta qué cambió, qué pruebas corriste y su resultado, y cualquier verificación que no pudiste ejecutar.
