# Arquitectura

Órbita es un **monolito modular**: un solo binario Go y una sola base de datos, organizados en módulos de negocio con límites claros. Es la forma más simple de operar (un despliegue, transacciones ACID entre módulos) sin pagar la complejidad de microservicios antes de necesitarla. La razón completa está en el [ADR 0001](adr/0001-monolito-modular.md).

## Estructura del repositorio

```
orbita-erp/
├── backend/
│   ├── cmd/
│   │   ├── api/            # punto de entrada del servidor HTTP (con DEMO_MODE recrea la demo al arrancar)
│   │   └── seed/           # genera la empresa demo desde la línea de comandos
│   └── internal/
│       ├── platform/       # piezas transversales, sin lógica de negocio
│       │   ├── auth/       # bcrypt, access token JWT, roles, principal en el contexto
│       │   ├── session/    # refresh tokens: emisión, rotación, reutilización, revocación
│       │   ├── config/     # configuración por variables de entorno
│       │   ├── database/   # pool pgx + migraciones SQL embebidas
│       │   └── httpx/      # JSON, errores (es/en), validación, aislamiento multi-tenant, middleware
│       ├── demo/           # empresa demo, creada a través de la propia API en memoria
│       ├── llm/            # cliente agnóstico para APIs compatibles con OpenAI
│       ├── modules/        # un paquete por capacidad de negocio
│       │   ├── identity/   # empresas, usuarios, sesiones, auditoría
│       │   ├── crm/        # contactos, pipeline, actividades
│       │   ├── inventory/  # productos y kardex
│       │   ├── sales/      # cotización → pedido → factura → pagos
│       │   ├── purchases/  # órdenes de compra y recepción
│       │   ├── einvoicing/ # facturación electrónica DIAN: CUFE, XML UBL, QR, resoluciones
│       │   ├── reports/    # consultas analíticas y tablero
│       │   └── assistant/  # asistente de IA con herramientas de solo lectura
│       └── server/         # router, autenticación, autorización, montaje de módulos
├── mobile/                 # app React Native con Expo (iOS, Android y web)
│   └── src/
│       ├── app/            # rutas de Expo Router: (tabs), contacto/[id], documento/[id]…
│       ├── components/     # UI nativa, iconos SVG, gráfico de ventas
│       ├── i18n/           # t(), catálogo inglés, selector de idioma
│       └── lib/            # cliente API, tokens (SecureStore / sessionStorage), formato, autor
├── frontend/
│   └── src/
│       ├── i18n/           # t(), catálogo inglés, proveedor y selector de idioma
│       ├── lib/            # cliente API, tokens, sesión, formato, tipos, rutas diferidas
│       ├── components/     # UI compartida (layout, modal, paginación, pestañas, paleta, gráfico)
│       └── features/       # una carpeta por pantalla/dominio
├── docs/                   # esta documentación + ADRs + capturas
├── .claude/skills/         # skills para agentes de IA (ver docs/skills.md)
├── compose.yaml            # stack completo
└── Makefile                # atajos de desarrollo
```

## Reglas de dependencia

```mermaid
flowchart TD
  cmd[cmd/api, cmd/seed] --> server
  server --> modules
  server --> platform
  modules --> platform
  assistant --> reports & crm & llm
  reports --> crm
  sales --> inventory
  purchases --> inventory
  platform -.no depende de.-> modules
```

1. `platform` no conoce a ningún módulo.
2. Los módulos dependen de `platform` y, solo cuando hay una relación de negocio real, de otro módulo a través de funciones exportadas (`sales` usa `inventory.MoveStock` y `purchases` usa `inventory.ReceiveStock`; `assistant` usa las consultas de `reports`). `einvoicing` no importa `sales`: lee las facturas por SQL y `sales` solo consulta si una factura ya es electrónica antes de anularla. No hay dependencias circulares; el compilador de Go las prohíbe.
3. Cada módulo expone un `Handler` con `Routes(chi.Router)`. El servidor solo los monta; no conoce sus detalles.
4. Estas reglas se verifican en cada `go test`: `internal/architecture_test.go` lee los imports con `go/parser` y falla si un módulo importa otro que no tiene permitido, si `platform` importa algo de arriba o si aparece un ciclo.

## Contexto y concurrencia

- **Contexto:** `cmd/api` crea el contexto raíz con `signal.NotifyContext`; al recibir SIGTERM el servidor deja de aceptar peticiones, espera hasta 15 s a las que están en curso y espera la goroutine de retención antes de cerrar el pool. Cada handler pasa `r.Context()` a PostgreSQL y al proveedor de IA (`http.NewRequestWithContext`): si el cliente se va, la consulta se cancela.
- **Contextos desligados a propósito** (`context.WithoutCancel` + tiempo límite propio): la bitácora de seguridad (un cliente que corta la conexión no borra su rastro), el cálculo compartido de la caché del tablero y la liberación del lock de migraciones.
- **Tiempos límite en todos los niveles:** timeouts del `http.Server` (cabeceras 10 s, lectura 30 s, escritura según la IA), `statement_timeout` (30 s, `DB_STATEMENT_TIMEOUT`) e `idle_in_transaction_session_timeout` (60 s) en cada conexión, y 15 s por cálculo de la caché.
- **Goroutines solo donde aportan:** `net/http` ya atiende cada petición en la suya. Las explícitas son: el servidor, la purga periódica, el cálculo de la caché (una por clave en vuelo, con coalescencia, recuperación de pánicos y espera cancelable por llamador) y las 11 consultas del tablero, en paralelo con `errgroup` acotado a 4 para no acaparar el pool.
- **Estado compartido:** mutex en la caché y el limitador; semáforo con canal para la IA (rechaza en vez de encolar); y los invariantes de datos en PostgreSQL (`FOR UPDATE`), probados con pedidos simultáneos y `-race`.

## Ciclo de vida de una petición

```mermaid
sequenceDiagram
  participant C as Cliente
  participant MW as Middleware
  participant H as Handler del módulo
  participant DB as PostgreSQL
  C->>MW: POST /api/documents/{id}/convert (Bearer JWT)
  MW->>MW: RequestID, IP real (TRUST_PROXY), Recoverer, idioma, cabeceras, CORS, límite de cuerpo
  MW->>MW: authenticate: valida firma, algoritmo, emisor, expiración y sid
  MW->>DB: ¿la sesión (sid) sigue activa? (logout o reutilización la cierran)
  MW->>DB: SELECT role, active FROM users WHERE id=? AND tenant_id=?
  MW->>MW: writeGuard: el rol viewer no puede escribir
  MW->>H: contexto con Principal{UserID, TenantID, Role}
  H->>DB: BEGIN y SELECT ... FOR UPDATE (bloquea el documento)
  H->>DB: valida transición, crea pedido, copia líneas, descuenta stock
  H->>DB: INSERT audit_log y COMMIT
  H-->>C: 201 + documento nuevo
```

## Principios SOLID aplicados

Se aplican donde reducen acoplamiento o facilitan probar, no como ceremonia. No hay capas «repositorio/servicio/controlador» en cada módulo: los handlers de CRUD simples hablan SQL directamente porque una capa más no aportaría nada (ver [ADR 0001](adr/0001-monolito-modular.md)).

| Principio | Dónde | Cómo |
| --- | --- | --- |
| **S**: responsabilidad única | `platform/session` | `Manager` solo gestiona el ciclo de vida de las sesiones; `PGStore` solo persiste; `auth.Tokens` solo firma y valida JWT; el handler de `identity` solo traduce HTTP. En los clientes, `TokenStorage` (web: `lib/tokens.ts`; app: `lib/storage.ts`) solo persiste el refresh token y `@orbita/api-client` decide cuándo renovarlo. |
| **O**: abierto/cerrado | `server.Module`, asistente, `httpx.Translate` | Un módulo nuevo implementa `Routes(chi.Router)` y se agrega a una lista; el servidor no cambia. El asistente recibe herramientas nuevas sin tocar el bucle de tool calling. Un mensaje de error nuevo se traduce agregando una entrada al catálogo. En el frontend, `Pager`, `Tabs` y `usePaged` sirven a cualquier lista. |
| **L**: sustitución de Liskov | `session.Store`, `llm` | `PGStore` y el `memStore` de las pruebas son intercambiables y cumplen el mismo contrato (`InTx` confirma la revocación aunque la función devuelva `ErrReused`). Cualquier proveedor compatible con OpenAI sustituye a otro sin cambios. |
| **I**: segregación de interfaces | `server.SessionChecker`, `identity.Sessions`, `identity.AccessIssuer` | Interfaces de uno a tres métodos definidas por quien las consume: el middleware de autenticación solo ve `Active`; `identity` solo ve `Start/Rotate/Revoke` e `Issue`. |
| **D**: inversión de dependencias | `server.New` (raíz de composición) | Los módulos reciben interfaces; solo `server.New` elige las implementaciones concretas (PostgreSQL, JWT HS256, reloj real). `session.Manager` recibe `Store` y `Clock`, por eso sus reglas (rotación, reutilización, vencimientos) se prueban en milisegundos sin base de datos. |

## Internacionalización

- **Clientes (web y app):** el texto en español es la clave (patrón *msgid* de gettext) y `i18n/en.ts` tiene el inglés. Se detecta el idioma del navegador o del teléfono; la persona puede cambiarlo y la elección se recuerda. `npm run i18n:check` (parte de `npm run lint`) falla si algún `t('…')` no tiene traducción. Fechas y números usan `Intl` con `es-CO` o `en-US`; la moneda la define la empresa.
- **API:** los mensajes se escriben en español y `httpx.Error` los traduce si `Accept-Language` pide inglés (lo indica `Content-Language`). `TestEveryUserMessageHasEnglish` recorre el código con `go/ast` y exige traducción para cada mensaje literal.
- **Asistente:** responde en el idioma de la interfaz.
- Los datos del negocio (nombres de productos, clientes, notas) no se traducen. Las etapas por defecto del pipeline sí, porque las crea el sistema.

## Multiempresa

Se usa **esquema compartido con columna `tenant_id`** ([ADR 0002](adr/0002-multitenancy-esquema-compartido.md)):

- Todas las tablas de negocio tienen `tenant_id`, y **toda** consulta filtra por el tenant del token, nunca por uno que venga en el cuerpo o la URL.
- Las llaves foráneas no saben de tenants, así que cualquier ID referenciado en una escritura pasa por `httpx.EnsureOwned`, que confirma que pertenece a la misma empresa. Sin esto, un usuario podría enlazar el cliente de otra empresa adivinando su UUID (IDOR).
- `TestTenantIsolation` intenta leer, editar, borrar y referenciar datos ajenos y espera 404/400 en todos los casos.

## Modelo de datos

```mermaid
erDiagram
  tenants ||--o{ users : tiene
  tenants ||--o{ contacts : tiene
  tenants ||--o{ products : tiene
  tenants ||--o{ pipeline_stages : define
  contacts ||--o{ contacts : "persona pertenece a empresa"
  contacts ||--o{ deals : ""
  pipeline_stages ||--o{ deals : ""
  contacts ||--o{ activities : ""
  deals ||--o{ activities : ""
  contacts ||--o{ documents : ""
  documents ||--o{ document_lines : contiene
  documents ||--o{ documents : "origen (cotización → pedido → factura)"
  products ||--o{ document_lines : ""
  documents ||--o{ payments : "factura recibe"
  products ||--o{ stock_movements : kardex
  documents ||--o{ stock_movements : "pedido genera"
  contacts ||--o{ purchase_orders : "proveedor"
  purchase_orders ||--o{ purchase_order_lines : contiene
  products ||--o{ purchase_order_lines : ""
  purchase_orders ||--o{ stock_movements : "recepción genera"
  tenants ||--o| einvoice_profiles : "datos fiscales"
  tenants ||--o{ billing_resolutions : "numeración DIAN"
  documents ||--o| einvoices : "factura electrónica"
  billing_resolutions ||--o{ einvoices : numera
  tenants ||--o{ audit_log : registra
```

Decisiones relevantes:

- **Un solo tipo `documents`** para cotizaciones, pedidos y facturas, con `kind` y `source_id`. Así la conversión copia líneas sin duplicar esquemas y la trazabilidad (de qué cotización salió una factura) es una consulta.
- **Importes calculados por PostgreSQL** en columnas generadas `numeric` (`line_subtotal`, `line_tax`), con redondeo a 2 decimales por línea. Ver [ADR 0003](adr/0003-dinero-en-postgres.md).
- **Stock como libro mayor:** `products.stock` es un saldo y `stock_movements` el detalle. Ninguna ruta edita el stock directamente; solo pedidos, anulaciones y ajustes con motivo ([ADR 0005](adr/0005-inventario-con-bloqueos.md)).
- **Numeración consecutiva por empresa y tipo** con `doc_sequences` (`INSERT … ON CONFLICT DO UPDATE … RETURNING`) dentro de la transacción del documento: no hay huecos por documentos fallidos.
- **Auditoría** en `audit_log` con usuario, acción, entidad y un resumen JSON.

## Máquina de estados de ventas

```mermaid
stateDiagram-v2
  direction LR
  state "Cotización: borrador" as q_draft
  state "Cotización: enviada" as q_sent
  state "Cotización: aceptada" as q_acc
  state "Cotización: rechazada" as q_rej
  state "Pedido: confirmado" as o_conf
  state "Pedido: entregado" as o_del
  state "Pedido: anulado" as o_can
  state "Factura: pendiente" as i_iss
  state "Factura: pago parcial" as i_par
  state "Factura: pagada" as i_paid
  state "Factura: anulada" as i_void

  [*] --> q_draft
  q_draft --> q_sent
  q_sent --> q_draft
  q_draft --> q_acc
  q_sent --> q_acc
  q_draft --> q_rej
  q_sent --> q_rej
  q_rej --> q_draft
  q_draft --> o_conf: convertir (descuenta stock)
  q_sent --> o_conf: convertir
  q_acc --> o_conf: convertir
  o_conf --> o_del
  o_conf --> o_can: anular (devuelve stock)
  o_del --> o_can: anular
  o_conf --> i_iss: facturar
  o_del --> i_iss: facturar
  i_iss --> i_par: pago parcial
  i_par --> i_paid: pago final
  i_iss --> i_paid: pago total
  i_iss --> i_void: anular sin pagos
  i_void --> o_conf: el pedido vuelve a facturable
```

Cada transición se ejecuta en una transacción que primero bloquea la fila del documento (`SELECT … FOR UPDATE`). Dos usuarios que facturan el mismo pedido al mismo tiempo no pueden generar dos facturas.

## Migraciones

Son archivos SQL en `backend/internal/platform/database/migrations/`, embebidos en el binario con `go:embed`. Al arrancar, la API toma un *advisory lock* de PostgreSQL (para que varias réplicas no migren a la vez) y aplica en orden las que falten, cada una en su propia transacción. Para cambiar el esquema se agrega un archivo nuevo (`003_…sql`); nunca se edita uno ya aplicado.

## Frontend

Detalle completo (patrones de React, sistema de diseño, seguridad en el cliente, accesibilidad): [frontend.md](frontend.md).

- **Por funcionalidad:** cada pantalla vive en `src/features/<dominio>`; lo compartido en `components/` y `lib/`.
- **Datos remotos con TanStack Query:** caché, deduplicación e invalidación por clave (`['documents']`, `['products']`…). El pipeline usa actualización optimista con reversión si la API falla.
- **Carga diferida** de las pantallas menos usadas con `React.lazy`; el asistente (que incluye el renderizador de Markdown) solo se descarga al abrirlo.
- **Sin dependencias de UI:** CSS propio con variables, componentes nativos accesibles (`<dialog>` para modales, `aria-pressed` en filtros, foco visible) e impresión de documentos con `@media print`.
- El backend es la fuente de verdad de los cálculos; el editor de documentos calcula totales en vivo con el mismo redondeo solo para mostrar.
