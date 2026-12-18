# Seguridad

Este documento describe el modelo de amenazas de Órbita, los controles implementados y las limitaciones conocidas. Para reportar una vulnerabilidad, ver [SECURITY.md](../SECURITY.md).

## Fronteras de confianza

```mermaid
flowchart LR
  subgraph Internet
    U[Navegador]
  end
  subgraph Servidor
    N[nginx] --> A[API Go] --> D[(PostgreSQL)]
  end
  subgraph Externo
    L[Proveedor de IA]
  end
  U -- "1: HTTP, datos no confiables" --> N
  A -- "2: SQL parametrizado" --> D
  A -- "3: resultados de herramientas" --> L
  L -- "4: respuesta del modelo, no confiable" --> A
```

Todo lo que entra por (1) y (4) se trata como no confiable.

## STRIDE

| Amenaza | Escenario | Controles |
| --- | --- | --- |
| **Suplantación** | Robo o falsificación de sesión | Patrón access token + refresh token (ver abajo). JWT HS256 con algoritmo fijo (`alg: none` y otros rechazados), emisor, expiración y `sid` obligatorios, secreto de ≥32 caracteres exigido al arrancar. Contraseñas con bcrypt costo 12. Mismo tiempo de respuesta exista o no el correo (evita enumeración). Rate limit de 10 intentos/5 min por IP (con IP real, no falsificable por cabeceras) y 20 fallos/15 min por cuenta. |
| **Manipulación** | Cambiar totales, precios o stock desde el cliente | Los totales los calcula PostgreSQL; el stock solo cambia por movimientos trazables; las transiciones de estado se validan en el servidor dentro de transacciones con bloqueo de fila. |
| **Repudio** | "Yo no anulé esa factura" | `audit_log` registra usuario, acción, entidad y resumen en cada cambio relevante. |
| **Divulgación** | Ver datos de otra empresa (IDOR) | `tenant_id` del token en cada consulta; `EnsureOwned` en cada ID referenciado; 404 idéntico para "no existe" y "es de otra empresa". Errores genéricos al cliente, detalle solo en logs. |
| **Denegación de servicio** | Cuerpos enormes, peticiones lentas, abuso del LLM | Límite de 1 MB por petición, `ReadHeaderTimeout`/`ReadTimeout`/`WriteTimeout`, paginación con máximo 200, topes de historial y rondas en el asistente. |
| **Elevación de privilegios** | Un vendedor se vuelve admin, o un viewer escribe | El rol se relee de la base en cada petición (no se confía en el del token); `writeGuard` central para viewer; nadie puede asignarse ni asignar el rol owner, ni modificarse a sí mismo. |

## Sesiones: access token + refresh token

| | Access token | Refresh token |
| --- | --- | --- |
| Formato | JWT HS256 (`sub`, `tid`, `role`, `sid`, `exp`) | 32 bytes aleatorios en base64url (opaco) |
| Vida | 15 min (`ACCESS_TOKEN_TTL`) | 24 h sin uso (`REFRESH_TOKEN_TTL`), máximo 7 días por sesión (`SESSION_MAX_TTL`) |
| Dónde vive en el cliente | Solo en memoria | Web: `sessionStorage` (muere con la pestaña). App: Keychain/Keystore vía `expo-secure-store` |
| Dónde vive en el servidor | En ningún lado (sin estado) | Solo su **hash SHA-256** en `refresh_tokens` |
| Uso | Cabecera `Authorization` en cada petición | Únicamente `POST /auth/refresh` y `POST /auth/logout` |

- **Rotación:** cada renovación entrega un refresh token nuevo y marca el anterior como usado (`SELECT … FOR UPDATE`, sin carreras).
- **Detección de reutilización** (RFC 9700 §4.14.2): si se presenta un refresh token ya usado, se revoca toda la familia (la sesión). Quien lo robó y la víctima quedan fuera; la víctima vuelve a entrar con su contraseña, el atacante no.
- **Logout real:** revoca la sesión en el servidor. Como el access token lleva `sid` y el middleware comprueba que la sesión siga activa, deja de servir de inmediato, sin esperar a que venza.
- **Desactivar un usuario** corta sus sesiones: `/auth/refresh` relee `active` y el middleware relee rol y estado en cada petición.
- Las respuestas con tokens llevan `Cache-Control: no-store`. Los refresh tokens vencidos se purgan al arrancar.
- Los clientes renuevan 30 s antes del vencimiento y tras un 401, con una única renovación en vuelo (dos rotaciones simultáneas del mismo token se tomarían por robo).

Pruebas: `internal/platform/session/session_test.go` (unidad, con un `Store` en memoria) y `TestRefreshRotatesAndDetectsReuse`, `TestLogoutRevokesAccessAndRefresh`, `TestRefreshDeniedForDeactivatedUserAndOtherTenantIsolation` (integración).

## Controles por capa

**HTTP**
- IP del cliente: por defecto `RemoteAddr`. Solo con `TRUST_PROXY=true` (detrás de nginx o Render) se usa la entrada **más a la derecha** de `X-Forwarded-For`, la que agregó el proxy propio; las anteriores las controla el cliente. Así el rate limit no se esquiva con cabeceras falsas (probado).
- Cabeceras: `X-Content-Type-Options`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `Cache-Control: no-store` en la API, CSP estricta en el frontend (`script-src 'self'`, sin recursos de terceros: las fuentes van empaquetadas).
- CORS por lista blanca exacta (en producción el frontend se sirve desde el mismo origen y CORS no se usa).
- `MaxBytesReader` de 1 MB.

**Entrada**
- Validación de longitud (en runas, no bytes), formato de correo, UUID, fechas `AAAA-MM-DD`, rangos numéricos (precios ≥ 0, IVA 0–100, cantidades > 0).
- Todo SQL es parametrizado. La única concatenación (nombre de tabla en `EnsureOwned`) usa una lista blanca en código y está anotada.

**Datos**
- Restricciones `CHECK` en la base como segunda línea de defensa (cantidades positivas, roles válidos, porcentajes en rango).
- Dinero en `numeric(14,2)`, nunca `float` en la base.

**Concurrencia**
- `SELECT … FOR UPDATE` sobre el documento y los productos afectados; probado con 10 pedidos concurrentes por 5 unidades.
- Las pruebas corren con `-race`.

**Cadena de suministro**
- `gosec` (SAST), `govulncheck` y `npm audit` en CI. Dependencias mínimas: el backend usa 4 módulos directos.
- Imágenes: Go en `distroless/static:nonroot` (sin shell ni gestor de paquetes); nginx sin privilegios.

**Frontend (web y app)**: CSP, anti-clickjacking, Markdown seguro, cierre por inactividad y entre pestañas: ver [frontend.md](frontend.md#seguridad-en-el-cliente).

**Asistente de IA**: ver la tabla de riesgos en [ai-assistant.md](ai-assistant.md#seguridad).

## Limitaciones conocidas y hoja de ruta

Se documentan con honestidad para que nadie las descubra en producción:

| Limitación | Riesgo | Mejora prevista |
| --- | --- | --- |
| El refresh token web está en `sessionStorage` | Un XSS podría leerlo. Mitigado: CSP estricta sin scripts de terceros, sin HTML de usuario, token de un solo uso con detección de reutilización y vida corta. Se eligió así porque la demo sirve web (GitHub Pages) y API (Render) en dominios distintos, donde las cookies de terceros fallan en Safari y Chrome. | Con web y API en el mismo dominio (Docker + nginx), refresh token en cookie `HttpOnly; Secure; SameSite=Strict; Path=/api/auth`. |
| Rate limit en memoria | No se comparte entre réplicas. | Redis o rate limit en el proxy. |
| Sin MFA | Contraseña como único factor. | TOTP para owner/admin. |
| El registro responde 409 si el correo ya existe | Permite saber si un correo tiene cuenta (limitado por el rate limit). | Respuesta uniforme + verificación por correo. |
| Sin Row-Level Security en PostgreSQL | El aislamiento depende del código de la aplicación (cubierto por pruebas). | Políticas RLS con `SET app.tenant_id` como defensa en profundidad. |
| Sin cifrado de campos | Datos sensibles en claro dentro de la base. | Cifrado en reposo del volumen y de respaldos. |

## Verificar localmente

```bash
make test       # incluye pruebas de aislamiento, roles, concurrencia y asistente
make security   # gosec + govulncheck + npm audit
```
