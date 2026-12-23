---
name: orbita-new-module
description: Agrega un módulo de negocio nuevo a Órbita (backend Go + migración + pruebas + pantalla React + docs) respetando la arquitectura de monolito modular y el aislamiento multi-tenant. Úsala cuando pidan una funcionalidad que no encaja en un módulo existente (compras, proveedores, bodegas, notas crédito…).
---

# Agregar un módulo a Órbita

Lee primero `AGENTS.md` y `docs/architecture.md`. Antes de crear un módulo, confirma que la funcionalidad no pertenece a uno existente (`identity`, `crm`, `inventory`, `sales`, `purchases`, `einvoicing`, `reports`, `assistant`).

## 1. Esquema

- Crea `backend/internal/platform/database/migrations/00N_<modulo>.sql` con el siguiente número libre. Nunca edites una migración existente.
- Toda tabla de negocio lleva `tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE` y un índice que empiece por `tenant_id`.
- Dinero en `numeric(14,2)`; porcentajes en `numeric(5,2)`; `CHECK` para rangos válidos. Si hay cálculos de importes, usa columnas generadas (ADR 0003).
- Consulta la skill `supabase-postgres-best-practices` para índices y tipos.

## 2. Backend

Crea `backend/internal/modules/<modulo>/`:

- `module.go`: comentario de paquete, `type Handler struct{ httpx.Base }`, `New(base httpx.Base) *Handler`, `Routes(r chi.Router)`.
- `handler.go`: handlers. Reglas obligatorias:
  - `p := httpx.Principal(r)` y **toda** consulta con `WHERE … tenant_id = $n` usando `p.TenantID`.
  - Todo ID recibido del cliente que se guarde como referencia pasa por `httpx.EnsureOwned(ctx, q, p.TenantID, "<tabla>", &id, "<etiqueta>")`. Si la tabla es nueva, agrégala a `ownedTables` en `platform/httpx/httpx.go`.
  - Errores para el usuario con `httpx.Errf(status, "mensaje en español")`; todo lo demás con `h.Fail(w, r, err)`.
  - Validación de entrada con `httpx.Trim`, `httpx.ValidUUID`, `httpx.ValidEmail`, rangos explícitos.
  - Operaciones con varias escrituras o que dependen de un estado: `pgx.BeginFunc` + `SELECT … FOR UPDATE`.
  - Registra cambios relevantes con `h.Audit(...)`.
- Registra el módulo en la lista `modules` de `backend/internal/server/server.go`.

## 3. Pruebas

En `backend/internal/server/server_test.go` (o un archivo nuevo del mismo paquete) agrega como mínimo:

- El flujo feliz completo.
- **Aislamiento:** con `e.newTenant()` dos veces, verifica que la empresa B recibe 404 al leer/editar/borrar registros de A y 400 al referenciar IDs de A.
- Permisos: un `viewer` recibe 403 al escribir.

Y las reglas puras (estados, validaciones, valores por defecto) en `internal/modules/<modulo>/rules.go`, con pruebas por tabla de casos en `rules_test.go` (sin base de datos; ver `sales/rules_test.go`).

Corre `make test` (requiere PostgreSQL; ver `docs/development.md`). Usa la skill `golang-testing` como guía.

## 4. Frontend

- Contrato: rutas y esquemas en `docs/openapi.yaml`; luego `make api-types` genera los tipos en `@orbita/api-client` (los usan web y app). `TestOpenAPIMatchesRoutes` falla si una ruta queda sin documentar.
- Pantalla en `frontend/src/features/<modulo>/<Nombre>Page.tsx` con `export default`, datos vía TanStack Query y `invalidateQueries` tras cada mutación.
- Ruta con `lazy()` en `frontend/src/main.tsx` y enlace en `frontend/src/components/Layout.tsx`.
- Reutiliza `PageHead`, `Modal`, `Field`, `ErrorBox`, `Empty`, `Segmented`, `useToast` y las clases de `styles.css`. No agregues librerías de UI.
- Respeta `can.write` / `can.manage` de `useAuth()` para ocultar acciones.

## 5. Documentación

- Endpoints en `docs/api.md`.
- Si tomaste una decisión de diseño no obvia, un ADR nuevo en `docs/adr/`.
- Actualiza `docs/roadmap.md` si el módulo estaba listado.

## 6. Cierre

Ejecuta la skill `orbita-pre-merge` antes de dar el trabajo por terminado.
