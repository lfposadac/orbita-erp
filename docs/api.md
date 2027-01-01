# Referencia de la API

Base: `/api`. El contrato completo, con los esquemas de cada respuesta, está en [`openapi.yaml`](openapi.yaml) (OpenAPI 3.1); `TestOpenAPIMatchesRoutes` verifica que coincide con las rutas de Go y de él se generan los tipos de la web y la app ([ADR 0012](adr/0012-contrato-openapi.md)). Todas las respuestas son JSON. Los errores tienen la forma `{"error": "mensaje para el usuario"}` y nunca incluyen detalles internos.

## Autenticación

Patrón **access token + refresh token**:

- El **access token** es un JWT HS256 de vida corta (`ACCESS_TOKEN_TTL`, 15 min). Va en `Authorization: Bearer <access_token>` en cada petición. Lleva `sid`, el id de la sesión: si la sesión se cierra, el access token deja de servir aunque no haya vencido.
- El **refresh token** es un valor opaco de 256 bits. Solo se envía a `/auth/refresh` y `/auth/logout`. Rota en cada uso; presentar uno ya usado revoca la sesión completa. Caduca tras `REFRESH_TOKEN_TTL` sin uso (24 h) y la sesión tiene una vida máxima de `SESSION_MAX_TTL` (7 días).

| Método | Ruta | Descripción |
| --- | --- | --- |
| `POST` | `/auth/signup` | Crea empresa + usuario dueño + etapas por defecto. Desactivable con `ALLOW_SIGNUP=false`. |
| `POST` | `/auth/login` | Abre sesión. Devuelve el par de tokens y el usuario. |
| `POST` | `/auth/refresh` | `{refresh_token}` → par nuevo (el anterior queda usado). 401 si es inválido, vencido o reutilizado. |
| `POST` | `/auth/logout` | `{refresh_token}` → 204. Revoca la sesión en el servidor. |
| `GET` | `/demo/stats` | Solo en la demo: aperturas, inicios de sesión y personas distintas por día (últimos 90). Sin datos personales. |
| `POST` | `/demo/visit` | Solo en la demo: la pantalla de inicio avisa que se abrió (`204`). Sin cookies ni IP guardada. |
| `POST` | `/auth/mfa` | `{mfa_token, code}` o `{mfa_token, recovery_code}` → par de tokens. Segundo paso cuando el login respondió `{mfa_required: true, mfa_token}`. |
| `GET` | `/me` | Usuario actual y datos de la empresa (moneda, IVA), `mfa_enabled`, `mfa_setup_required` y `pending_consents`. |

El registro exige `accept_terms: true` y `accept_privacy: true`; la API guarda la versión aceptada, la fecha y la IP.

### Cuenta, seguridad y privacidad

| Método | Ruta | Quién | Notas |
| --- | --- | --- | --- |
| `POST` | `/me/password` | todos | `{current_password, new_password}`; cierra las demás sesiones |
| `POST` | `/me/sessions/revoke` | todos | Cierra las demás sesiones |
| `POST` | `/me/mfa/setup` | todos | `{password}` → `{secret, otpauth_url, qr}` |
| `POST` | `/me/mfa/enable` | todos | `{code}` → `{recovery_codes[10]}` (se muestran una sola vez) |
| `POST` | `/me/mfa/disable` | todos | `{password, code}` o `{password, recovery_code}`; `403` si la empresa lo exige |
| `POST` | `/me/consents` | todos | `{kinds: ["terms","privacy"]}` acepta la versión vigente |
| `GET` | `/me/export` | todos | Descarga JSON con perfil, consentimientos, sesiones y actividad propios |
| `GET` | `/tenant/export` | owner | Descarga JSON con todos los datos de la empresa |
| `DELETE` | `/tenant` | owner | `{password, confirm: "<nombre de la empresa>"}`; irreversible; `403` en la demo |
| `DELETE` | `/users/{id}` | owner, admin | Borra al usuario; un admin no borra a otro admin |

Si la empresa exige MFA a dueños y administradores y la persona no la tiene, cualquier otra ruta responde `403` con `{"code": "mfa_setup_required"}`.

`signup` y `login` tienen un límite de 10 intentos cada 5 minutos por IP (más 20 fallos por cuenta cada 15 minutos); `refresh` y `logout`, 60 cada 5 minutos. Las respuestas con tokens llevan `Cache-Control: no-store`.

Los errores se devuelven en el idioma de `Accept-Language` (español o inglés; español por defecto) y la respuesta lo indica con `Content-Language`.

```bash
curl -s localhost:8080/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"demo@orbita.dev","password":"demo-orbita-2026"}'
# {"access_token":"eyJ...","token_type":"Bearer","expires_at":"2026-12-18T22:15:00Z",
#  "refresh_token":"Qx3…(43 caracteres)","refresh_expires_at":"2026-12-19T22:00:00Z",
#  "user":{"id":"…","name":"Valentina Ríos","role":"owner","company":"Andina Tech Supply","currency":"COP","tax_rate":19,…}}

curl -s localhost:8080/api/auth/refresh -H 'Content-Type: application/json' -d '{"refresh_token":"Qx3…"}'
```

## Roles

| Rol | Leer | Crear y editar | Usuarios, ajustes, auditoría |
| --- | :-: | :-: | :-: |
| `owner` | ✓ | ✓ | ✓ |
| `admin` | ✓ | ✓ | ✓ |
| `sales` | ✓ | ✓ | |
| `viewer` | ✓ | | |

Un `viewer` recibe `403` en cualquier método distinto de `GET` (excepto el chat del asistente, que es de solo lectura).

## Códigos de estado

| Código | Significado |
| --- | --- |
| `400` | Datos inválidos, o un ID referenciado no existe en tu empresa |
| `401` | Sin token, token inválido o expirado, o usuario desactivado |
| `403` | Tu rol no permite la acción |
| `404` | No existe (o pertenece a otra empresa: no se distingue a propósito) |
| `409` | Conflicto de negocio: transición no permitida, stock insuficiente, duplicado |
| `429` | Demasiados intentos de inicio de sesión |
| `502` | El proveedor de IA falló |
| `503` | Asistente no configurado, o base de datos no disponible |

## Paginación y búsqueda

Las listas aceptan `limit` (1–200, por defecto 50) y `offset`. Varias aceptan `q` para búsqueda parcial sin distinguir mayúsculas.

## Empresa y usuarios

| Método | Ruta | Rol | Cuerpo / parámetros |
| --- | --- | --- | --- |
| `PUT` | `/settings` | owner, admin | `{company, currency, tax_rate, require_mfa_admins?}` |
| `GET` | `/users` | todos | |
| `POST` | `/users` | owner, admin | `{name, email, password, role}` (`role` ≠ owner) |
| `PATCH` | `/users/{id}` | owner, admin | `{role?, active?}`. No aplica al dueño ni a uno mismo. |
| `GET` | `/audit` | owner, admin | `limit`, `offset`. Incluye eventos de seguridad (`entity: "security"`) con `ip` |

## CRM

| Método | Ruta | Notas |
| --- | --- | --- |
| `GET` | `/contacts` | `q`, `kind=company\|person` |
| `POST` | `/contacts` | `{kind, name, email, phone, tax_id, company_id, city, address, source, tags[], notes, owner_id}` |
| `GET` / `PUT` / `DELETE` | `/contacts/{id}` | No se puede borrar un contacto con documentos de venta (`409`) |
| `GET` | `/stages` | Etapas del pipeline con probabilidad |
| `GET` | `/deals` | `contact_id` opcional |
| `POST` / `PUT` | `/deals`, `/deals/{id}` | `{title, value, stage_id, contact_id, owner_id, expected_close}` |
| `PATCH` | `/deals/{id}/stage` | `{stage_id}`; marca `closed_at` al entrar a ganado/perdido |
| `DELETE` | `/deals/{id}` | |
| `GET` | `/activities` | `contact_id`, `deal_id`, `status=open\|done` |
| `POST` | `/activities` | `{kind: call\|meeting\|task\|note\|email, subject, body, due_at, contact_id, deal_id}` |
| `PATCH` | `/activities/{id}` | `{done}` |
| `DELETE` | `/activities/{id}` | |

## Inventario

| Método | Ruta | Notas |
| --- | --- | --- |
| `GET` | `/products` | `q`, `low=1` para solo los que están en o bajo el mínimo |
| `POST` | `/products` | `{sku, name, unit_price, cost, tax_rate, track_stock, min_stock, initial_stock, active}` |
| `PUT` | `/products/{id}` | Igual que crear, pero **no** cambia el stock |
| `POST` | `/products/{id}/adjust` | `{qty, reason}`; `qty` negativo para salidas. `409` si el stock quedaría negativo. |
| `GET` | `/products/{id}/movements` | Kardex: últimos 100 movimientos |

## Ventas

| Método | Ruta | Notas |
| --- | --- | --- |
| `GET` | `/documents` | `kind=quote\|order\|invoice`, `status` (o `overdue`), `q`, `contact_id` |
| `POST` | `/documents` | Crea cotización (`kind: quote`) o pedido directo (`kind: order`, descuenta stock) |
| `GET` | `/documents/{id}` | Incluye `lines`, `payments` y `related` (documentos de origen y derivados) |
| `PUT` | `/documents/{id}` | Reemplaza cliente, fechas, notas y líneas. Solo cotizaciones en borrador o enviadas. |
| `POST` | `/documents/{id}/status` | `{status}`. Cotización: `sent`, `accepted`, `rejected`, `draft`. Pedido: `delivered`. |
| `POST` | `/documents/{id}/convert` | Cotización → pedido (descuenta stock) o pedido → factura. `{due_days}` opcional (30). |
| `POST` | `/documents/{id}/cancel` | Anula pedido (devuelve stock) o factura sin pagos (el pedido vuelve a facturable) |
| `POST` | `/documents/{id}/payments` | `{amount, method: transfer\|cash\|card\|other, reference, paid_at}`. No puede superar el saldo (total − pagos − notas crédito). |
| `POST` | `/documents/{id}/credit-notes` | Nota crédito sobre una factura emitida, con pago parcial o pagada: `{reason, restock, lines: [{line_id, qty}]}`. Acredita cantidades de las líneas con su mismo precio, descuento e IVA, sin superar lo facturado menos lo ya acreditado; con `restock` la mercancía vuelve al inventario. Responde la nota (`NC-00001`); la factura queda `partial`, `paid` o `credited`, y un saldo negativo es a favor del cliente. Las ventas de los reportes restan las notas en su fecha. |
| `POST` | `/documents/{id}/debit-notes` | Nota débito sobre una factura emitida, con pago parcial o pagada: `{reason, lines: [{description, qty, unit_price, tax_rate}]}` (o `product_id`). Cobra intereses, gastos o un mayor valor sin cambiar la factura. Responde la nota (`ND-00001`), que es su propia cuenta por cobrar: vence con el plazo de la factura contado desde hoy, recibe pagos (`/payments`) y suma en ventas, cartera y vencidas. |

Las líneas aceptan `product_id` (completa descripción, precio e IVA desde el producto si no se envían) o una línea libre con `description` y `unit_price`:

```bash
curl -s localhost:8080/api/documents -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{
  "kind": "quote",
  "contact_id": "6b0c…",
  "lines": [
    {"product_id": "a1f3…", "qty": 4, "discount_pct": 10},
    {"description": "Configuración en sitio", "qty": 1, "unit_price": 250000}
  ]
}'
```

Los totales (`subtotal`, `tax_total`, `total`) los calcula PostgreSQL; el cliente nunca los envía.

## Compras

| Método | Ruta | Notas |
| --- | --- | --- |
| `GET` | `/purchases` | `status=draft\|sent\|partial\|received\|cancelled`, `supplier_id`, `q` (número o proveedor) |
| `POST` | `/purchases` | `{supplier_id, expected_date, notes, lines: [{product_id, qty, unit_cost, tax_rate, description}]}`. Sin `unit_cost` toma el costo del producto; sin `tax_rate`, su IVA. Crea un borrador `OC-00001`. |
| `GET` | `/purchases/{id}` | Incluye `lines` con `received_qty` |
| `PUT` | `/purchases/{id}` | Reemplaza proveedor, fechas, notas y líneas. Solo en borrador. |
| `PATCH` | `/purchases/{id}/status` | `{status: sent\|draft}` |
| `POST` | `/purchases/{id}/receive` | `{lines: [{line_id, qty}]}`; sin cuerpo recibe todo lo pendiente. Suma stock, registra el movimiento y recalcula el costo promedio ([ADR 0013](adr/0013-compras-y-costo-promedio.md)). `400` si se recibe más de lo pendiente. |
| `POST` | `/purchases/{id}/cancel` | Solo si no ha llegado nada |

## Facturación electrónica

La parte de Órbita del anexo técnico 1.9 de la DIAN: numeración, CUFE, XML UBL 2.1 y QR. Guía completa en [einvoicing.md](einvoicing.md).

| Método | Ruta | Notas |
| --- | --- | --- |
| `GET` | `/einvoicing` | Datos fiscales, proveedor y resoluciones con su estado (quedan pocos números, vence pronto, agotada, vencida). Solo owner y admin |
| `PUT` | `/einvoicing/profile` | `{nit, dv, legal_name, person_type, tax_level_codes, tax_scheme, address, city, city_code, department, department_code, postal_code, phone, email, environment: test\|production}`. Verifica el dígito de verificación y los códigos DANE |
| `POST` | `/einvoicing/resolutions` | `{resolution_number, prefix, from_number, to_number, next_number?, valid_from, valid_to, technical_key, active?}`. La clave técnica se cifra y nunca se devuelve; la nueva queda activa salvo `active: false` |
| `PATCH` | `/einvoicing/resolutions/{id}` | `{active}`. Activar una desactiva la anterior |
| `POST` | `/documents/{id}/einvoice` | Emite la factura electrónica de una factura: número de la resolución activa, CUFE y XML. Sobre una nota crédito cuya factura ya es electrónica, emite la nota crédito electrónica: prefijo de notas, CUDE con el PIN del software y referencia a la factura; cuerpo opcional `{concept}` (1 a 5, tabla 13.2.4 del anexo). `201` la primera vez, `200` si ya existía (mismo número y CUFE o CUDE). `409` sin datos fiscales, sin resolución usable, sin PIN del software, si la factura de la nota no es electrónica o si el documento está anulado; `400` si el documento del cliente o el concepto no son válidos |
| `GET` | `/documents/{id}/einvoice` | Tipo (`invoice` o `credit_note`), número, CUFE o CUDE, estado, URL del QR, resolución (facturas), corrección (notas: concepto y factura que corrige) y emisor |
| `GET` | `/documents/{id}/einvoice/xml` | `{filename, content}` con el XML UBL 2.1 sin firmar |
| `POST` | `/documents/{id}/einvoice/send` | Reintenta la transmisión con el mismo XML. `409` sin proveedor o si ya se transmitió |

El detalle de una factura o una nota crédito (`GET /documents/{id}`) trae `einvoice: {number, cufe, status, environment}` cuando ya es electrónica. Anular una factura electrónica responde `409`: se corrige con una nota crédito.

## Reportes y asistente

| Método | Ruta | Notas |
| --- | --- | --- |
| `GET` | `/dashboard` | KPIs, ventas de 6 meses, pipeline por etapa, top productos, stock bajo, vencidas, próximas actividades |
| `GET` | `/ai/status` | `{enabled, model}` |
| `POST` | `/ai/chat` | `{messages: [{role: user\|assistant, content}]}` (máx. 20). Devuelve `{answer, steps}`. Los mensajes con otros roles se descartan. |
| `POST` | `/ai/chat/stream` | Igual, con la respuesta en Server-Sent Events: `step`, `delta`, `reset`, `done`, `error` ([detalle](ai-assistant.md#respuesta-en-streaming)). |
| `GET` | `/health` | Público. `200` si la base de datos responde. |
