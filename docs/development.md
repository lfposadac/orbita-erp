# Desarrollo

## Requisitos

- Go 1.26+
- Node 22+
- Docker (para PostgreSQL), o un PostgreSQL 16 local

## Entorno local

```bash
make db      # PostgreSQL 16 en Docker, con bases orbita y orbita_test
make seed    # empresa demo: demo@orbita.dev / demo-orbita-2026
make api     # API en http://localhost:8080
make web     # frontend en http://localhost:5173 (Vite redirige /api a :8080)
make mobile  # app Expo; en el teléfono usa EXPO_PUBLIC_API_URL=http://<IP-de-tu-PC>:8080
```

Para la app desde el navegador en desarrollo, agrega su origen a `CORS_ORIGINS` (por ejemplo `http://localhost:8081`). Desde Expo Go no hace falta CORS.

`make help` lista todos los atajos.

## Pruebas

```bash
make test        # todo, con detector de carreras, contra PostgreSQL real
make test-unit   # sin base de datos (las de integración se omiten solas)
```

Hay dos niveles:

- **Unitarias**, sin base de datos, con [testify](https://github.com/stretchr/testify): `require` para precondiciones, `assert` para verificaciones, `suite` cuando varias pruebas comparten preparación y `mock` para aislar una pieza de sus dependencias. Los mocks implementan las interfaces que el código ya usa (`session.Store`/`Tx`, `identity.Sessions`/`AccessIssuer`/`Sealer`, `assistant.Chatter`), se escriben a mano en archivos `*_test.go` y cada prueba termina con `AssertExpectations`. Sirven para verificar interacciones exactas («al reutilizar un token se revoca la familia y no se emite otro») y para simular fallos de la base o del proveedor de IA.
- **Reglas de negocio** (`internal/modules/<m>/rules.go`): lo que decide qué se permite (estados, validaciones, valores por defecto) vive en funciones puras, sin base de datos ni HTTP, y se prueba con tablas de casos en `rules_test.go`. Los handlers las aplican dentro de la transacción. Los importes de las líneas los sigue calculando PostgreSQL (`numeric`, columnas generadas).
- **Integración** (`backend/internal/server/*_test.go`): levantan el router completo en memoria y usan una base real. No usan mocks de base de datos a propósito: lo que más importa probar (aislamiento entre empresas, bloqueos, restricciones, cálculos en `numeric`) vive en PostgreSQL.

Guía de testify del proyecto: skill `golang-stretchr-testify` (`.claude/skills/`).

| Prueba | Qué protege |
| --- | --- |
| `TestSignupLoginAndMe` | Registro, validación de clave, correo duplicado sin distinguir mayúsculas, sesión |
| `TestTenantIsolation` | Que una empresa no pueda leer, editar, borrar ni referenciar datos de otra |
| `TestSalesFlowStockAndPayments` | Totales con descuento e IVA, numeración, conversiones, stock, pagos parciales, sobrepago, anulaciones |
| `TestConcurrentOrdersNeverOversell` | 10 pedidos simultáneos sobre 5 unidades: exactamente 5 pasan |
| `TestRolesAndDeactivation` | Permisos por rol y que desactivar a un usuario invalide su token al instante |
| `TestAssistantUsesTenantScopedTools` | Con un proveedor de IA falso: herramientas limitadas al tenant y descarte de mensajes `system` del cliente |
| `TestRefreshRotatesAndDetectsReuse` | El refresh token rota en cada uso; reutilizar uno viejo revoca la sesión entera |
| `TestLogoutRevokesAccessAndRefresh` | Cerrar sesión invalida en el servidor el access y el refresh token |
| `TestRefreshDeniedForDeactivatedUserAndOtherTenantIsolation` | Un usuario desactivado no renueva; los tokens no cruzan empresas |
| `TestDashboardCacheIsPerTenantAndInvalidatedOnWrite` | La caché del tablero se invalida al escribir y nunca sirve datos de otra empresa |
| `TestAssistantLimitsQuestionsPerUser` | Límite de preguntas por persona al asistente |
| `TestLoginRateLimitCannotBeBypassedWithSpoofedHeaders` y relacionadas | IP real tras proxy y límite de fallos por cuenta |
| `TestErrorsFollowAcceptLanguage` | Errores en español o inglés según `Accept-Language` |
| `auth_test.go` | JWT expirado, otra clave, `alg: none`, rol inválido, sin expiración, sin sesión |
| `session_test.go` | Rotación, reutilización, vencimiento por inactividad y absoluto, sin base de datos (con un `Store` en memoria) |
| `manager_mock_test.go` | `Manager` con `MockStore`/`MockTx`: qué se llama y qué no al rotar, reutilizar o vencer; un error de la base no se disfraza de «sesión inválida» |
| `cache_test.go` | Coalescencia de 100 llamadas, vencimiento, invalidación, tamaño acotado, pánico convertido en error, espera cancelable, cálculo desligado y con tiempo límite |
| `identity/handler_unit_test.go` | Handlers de sesión con mocks: logout, renovación (401 frente a 500), desafío MFA vencido, sin tocar la base |
| `assistant/handler_unit_test.go` | Asistente con modelo falso: sin modelo, cupos llenos, límite por persona, herramientas sin parámetro de empresa, errores de la base ocultos al modelo |
| `sales/rules_test.go` | Ciclo cotización → pedido → factura caso por caso (qué se edita, convierte, anula o paga en cada estado), cambios de estado manuales, validación de líneas y datos del catálogo, plazo de pago, pagos parciales, saldo exacto y sobrepago |
| `crm/rules_test.go`, `inventory/rules_test.go` | Validación de contactos, negocios, actividades, productos y ajustes de inventario (valores por defecto, límites, stock negativo) |
| `reports/reports_test.go`, `assistant/daterange_test.go` | Límites de mes (bisiestos, zona horaria) y fechas que el modelo de IA envía a las herramientas |
| `internal/architecture_test.go` | Dependencias permitidas entre módulos, `platform` sin dependencias hacia arriba, grafo sin ciclos |
| `TestAssistantProviderErrorsAreNotLeaked` | El mensaje del proveedor de IA (claves, IPs internas) no llega al cliente |
| `i18n_test.go` | Negociación de idioma y que **cada** mensaje de error del código tenga traducción (recorre el código con `go/ast`) |

Para ver los logs del servidor durante las pruebas: `TEST_VERBOSE_LOG=1 make test`.

Las pruebas de integración del servidor tardan varios minutos con `-race`: cada registro e inicio de sesión hashea con bcrypt costo 12, mucho más lento bajo el detector de carreras. Por eso `make test` y el CI usan `-timeout 20m` en vez de los 10 minutos por defecto de Go.

### Web, app y cliente de la API

```bash
make test-web    # Vitest: @orbita/api-client, web y app
make up && docker compose run --rm api /seed && make e2e   # Playwright contra el stack completo
```

| Prueba | Qué protege |
| --- | --- |
| `packages/api-client/src/client.test.ts` | Contra un servidor falso con refresh tokens de un solo uso: 10 peticiones simultáneas con el token por vencer hacen **un solo** `POST /auth/refresh`; tras un 401 se renueva y se reintenta; si la renovación falla se avisa la sesión perdida sin reintentar; nunca se reutiliza un refresh token; cierre de sesión con y sin red; errores con el mensaje y el código del servidor |
| `frontend/src/lib/tokens.test.ts` | El refresh token va a `sessionStorage` (nada en `localStorage`), se borran los formatos viejos y sin almacenamiento la sesión vive en memoria |
| `frontend/src/lib/api.test.ts` | La web no envía cookies ni `Referer` y pide los errores en el idioma de la interfaz |
| `frontend/src/i18n/i18n.test.ts`, `mobile/src/i18n/i18n.test.ts` | Idioma inicial (navegador o dispositivo, elección guardada), traducción con respaldo en español, variables, plurales, avisos de cambio y que cada traducción conserve las variables del original |
| `frontend/e2e/sales-flow.spec.ts` | En Chromium contra nginx + API + PostgreSQL: cotización → pedido → factura → pago parcial, con totales, saldo y documentos relacionados. Corre en CI (job `e2e`) |
| `frontend/e2e/purchase-flow.spec.ts` | Orden de compra → enviada → recepción parcial → recepción del resto |
| `frontend/e2e/einvoice-flow.spec.ts` | Ajustes con la resolución de pruebas, pedido → factura → factura electrónica con CUFE, QR y descarga del XML; la factura ya no se puede anular |
| `frontend/src/lib/nit.test.ts` | Dígito de verificación del NIT, igual al de la API |
| `backend/internal/modules/einvoicing/*_test.go` | CUFE contra el ejemplo oficial del anexo, dígito de verificación, documento del adquirente, XML UBL bien formado y consistente, estados de la resolución; `FuzzParseTaxID` |
| `backend/internal/server/einvoicing_test.go` | Flujo completo, numeración consecutiva y acotada, emisiones simultáneas sin números repetidos ni huecos, aislamiento y roles, eliminar la empresa, y un proveedor falso con `testify/mock` (aceptada, falla, rechazo y reintento) |
| `*/fuzz_test.go` (`make fuzz`) | Fuzzing de validadores, reglas de negocio y del streaming de IA; los casos que fallen quedan en `testdata/fuzz/` |

## Calidad

```bash
make lint       # gofmt, go vet, eslint, tsc y verificación de traducciones (web y app)
make security   # gosec, govulncheck, npm audit
./loadtest/run.sh   # prueba de carga (ver docs/scaling.md)
```

CI (`.github/workflows/ci.yml`) corre todo esto en cada push y pull request, más la construcción de las imágenes Docker.

## Convenciones

**Idiomas**
- Todo texto visible va con `t('Texto en español')` y su traducción en `src/i18n/en.ts`. `npm run lint` falla si falta alguna.
- Todo mensaje de error de la API va con `httpx.Error`/`Errf` en español y su traducción en `backend/internal/platform/httpx/i18n.go`. `go test ./internal/platform/httpx` falla si falta alguna.

**Go**
- Errores de dominio con `httpx.Errf(status, "mensaje para el usuario")`; cualquier otro error se registra y llega al cliente como `500 error interno`.
- Toda consulta lleva `tenant_id`. Todo ID que llega del cliente y se guarda como referencia pasa por `httpx.EnsureOwned`.
- Operaciones que tocan varias tablas o dependen de un estado: `pgx.BeginFunc` y `SELECT … FOR UPDATE` sobre la fila que decide.
- Consultas reutilizables (reportes) como funciones puras que reciben `httpx.Querier`, para usarlas con el pool o dentro de una transacción.
- Cambios de esquema: un archivo nuevo en `migrations/`, nunca editar uno aplicado.
- Mensajes al usuario en español; código e identificadores en inglés.

**Frontend**
- Una carpeta por dominio en `src/features`. Componentes compartidos en `src/components`.
- Datos remotos solo con TanStack Query; después de una mutación se invalidan las claves afectadas (por ejemplo, un pedido invalida `documents`, `products` y `dashboard`).
- Sin librerías de UI: los estilos viven en `styles.css` con variables. Accesibilidad básica obligatoria: etiquetas en campos, foco visible, `aria-*` en controles personalizados.
- Textos en tono directo, en segunda persona y con mayúscula solo al inicio.

## Agregar un módulo

1. Crea `backend/internal/modules/<nombre>/` con `module.go` (`Handler`, `New`, `Routes`) y `handler.go`.
2. Si necesita tablas, agrega `migrations/00N_<nombre>.sql` con `tenant_id` e índices por tenant.
3. Regístralo en la lista `modules` de `internal/server/server.go`.
4. Agrega pruebas de integración, incluida una de aislamiento entre empresas.
5. Contrato: documenta las rutas y esquemas en `docs/openapi.yaml` y corre `make api-types` (genera los tipos de `@orbita/api-client`; `TestOpenAPIMatchesRoutes` falla si falta una ruta).
6. Frontend: pantalla en `features/<nombre>/`, ruta perezosa en `main.tsx` y enlace en `components/Layout.tsx`.
7. Resume los endpoints en `docs/api.md`.

La skill `orbita-new-module` guía a un agente de IA por estos pasos.

## Datos demo

`cmd/seed` crea "Andina Tech Supply": 4 usuarios, 20 productos, 27 contactos, 16 negocios, 6 meses de cotizaciones, pedidos, facturas y pagos, y actividades. Usa la propia API en memoria, así que los datos respetan las mismas reglas que la aplicación. Es determinista: siempre genera lo mismo.

| Usuario | Rol |
| --- | --- |
| demo@orbita.dev | Dueño |
| santiago@orbita.dev, camila@orbita.dev | Ventas |
| andres@orbita.dev | Solo lectura |

Todos con la clave `demo-orbita-2026`.
