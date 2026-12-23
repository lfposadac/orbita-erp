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

## Cuentas: MFA, contraseñas y eventos

- **Verificación en dos pasos (TOTP, RFC 6238)** opcional para todos y exigible por la empresa a dueños y administradores ([ADR 0010](adr/0010-mfa-totp.md)). El login con MFA devuelve un token intermedio de 5 minutos con otra audiencia (`orbita-mfa`), que no sirve como access token. Ventana de ±30 s, un código no se acepta dos veces y hay 5 intentos por usuario cada 15 minutos. 10 códigos de recuperación de un solo uso, guardados como hash.
- **Secretos en reposo**: el secreto TOTP se cifra con AES-256-GCM (`platform/secretbox`) usando `DATA_ENCRYPTION_KEY`, distinta de `JWT_SECRET`, y el id del usuario como dato asociado: copiar el secreto cifrado a otro usuario no funciona.
- **Contraseñas** (NIST SP 800-63B): 10 a 72 caracteres, sin reglas de composición, rechazo de 9.151 contraseñas comunes, de caracteres repetidos o secuencias y de las que contienen el nombre, el correo o la empresa. Cambiarla exige la actual y cierra las demás sesiones.
- **Eventos de seguridad** con IP y navegador en la bitácora y en los logs (`category=security`): registro, inicios exitosos y fallidos, MFA, contraseña, sesiones, reutilización de tokens, consentimientos y exportaciones.
- **Bitácora inmutable**: un trigger impide `UPDATE`, `DELETE` y `TRUNCATE`. Solo la purga por retención y la eliminación de una empresa, que activan `orbita.audit_purge` dentro de su transacción, pueden borrar; y al eliminar un usuario solo se permite poner su `user_id` en `NULL`.
- **Configuración de producción**: con `APP_ENV=production` la API no arranca con secretos de ejemplo, CORS abierto, modo demo o tokens de más de una hora.

El estado de cada control frente a ISO/IEC 27002 y SOC 2 está en [compliance/](compliance/README.md).

## Controles por capa

**HTTP**
- IP del cliente: por defecto `RemoteAddr`. Solo con `TRUST_PROXY=true` (detrás de nginx o Render) se usa la entrada **más a la derecha** de `X-Forwarded-For`, la que agregó el proxy propio; las anteriores las controla el cliente. Así el rate limit no se esquiva con cabeceras falsas (probado).
- Cabeceras: `X-Content-Type-Options`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `Permissions-Policy`, `Cross-Origin-Opener-Policy`, `Cross-Origin-Resource-Policy`, `Cache-Control: no-store` y HSTS (cuando la petición llega por TLS) en la API; CSP estricta en el frontend (`script-src 'self'`, sin recursos de terceros: las fuentes van empaquetadas).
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
- `gosec` y CodeQL (SAST), `govulncheck` y `npm audit` (SCA), gitleaks (secretos), revisión de dependencias en cada PR, Dependabot y SBOM CycloneDX en CI. Dependencias mínimas en el backend.
- Herramientas de CI compiladas desde el proxy de módulos de Go (verificadas contra la base de sumas) en vez de Actions de terceros con etiquetas mutables.
- Imágenes: Go en `distroless/static:nonroot` (sin shell ni gestor de paquetes); nginx sin privilegios. En compose: solo lectura, `cap_drop: ALL`, `no-new-privileges`, límites de memoria y procesos; PostgreSQL con SCRAM-SHA-256 y sin puertos publicados.

**Frontend (web y app)**: CSP, anti-clickjacking, Markdown seguro, cierre por inactividad y entre pestañas: ver [frontend.md](frontend.md#seguridad-en-el-cliente).

**Asistente de IA**: ver la tabla de riesgos en [ai-assistant.md](ai-assistant.md#seguridad).

## Pruebas de seguridad automáticas

Además de las pruebas de integración (aislamiento, IDOR, roles, MFA, sesiones, concurrencia) y del análisis estático, el CI ataca la aplicación:

- **Fuzzing de Go** (`scripts/fuzz.sh`, job `fuzz`): validadores (`Trim`, correo, UUID, rangos, redondeo), reglas de ventas, CRM e inventario, y el lector del streaming del proveedor de IA reciben entradas aleatorias durante 15 s cada uno. Un caso que falle queda en `testdata/fuzz/` y se repite en cada `go test`. Lo que encontró al agregarlo:
  - **NaN e infinitos pasaban las validaciones** de cantidades, precios, descuentos, IVA y ajustes de inventario, porque `v < 0 || v > max` es falso para NaN. JSON no transporta NaN, así que no era explotable desde la API, pero cada capa valida por su cuenta: ahora se usa `httpx.InRange`, que los rechaza.
  - `httpx.Trim` podía dejar un espacio al final cuando el corte caía justo después de uno.
- **DAST con OWASP ZAP** (job `dast`): levanta el stack de producción con `docker compose`, corre un escaneo pasivo con spider de la web y un escaneo **activo y con sesión** de cada operación de `docs/openapi.yaml`. Las reglas de [`.zap/rules.tsv`](../.zap/rules.tsv) definen qué rompe el CI (cabeceras de seguridad, inyección SQL y de comandos, XSS, path traversal, errores con detalles internos) y justifican cada excepción. Los reportes HTML y JSON quedan como artefacto del job y el conteo por riesgo en su resumen.

## Limitaciones conocidas y hoja de ruta

Se documentan con honestidad para que nadie las descubra en producción:

| Limitación | Riesgo | Mejora prevista |
| --- | --- | --- |
| El refresh token web está en `sessionStorage` | Un XSS podría leerlo. Mitigado: CSP estricta sin scripts de terceros, sin HTML de usuario, token de un solo uso con detección de reutilización y vida corta. Se eligió así porque la demo sirve web (GitHub Pages) y API (Render) en dominios distintos, donde las cookies de terceros fallan en Safari y Chrome. | Con web y API en el mismo dominio (Docker + nginx), refresh token en cookie `HttpOnly; Secure; SameSite=Strict; Path=/api/auth`. |
| Rate limit en memoria | No se comparte entre réplicas. | Redis o rate limit en el proxy. |
| El registro responde 409 si el correo ya existe | Permite saber si un correo tiene cuenta (limitado por el rate limit). | Respuesta uniforme + verificación por correo. |
| Sin Row-Level Security en PostgreSQL | El aislamiento depende del código de la aplicación (cubierto por pruebas). | Políticas RLS con `SET app.tenant_id` como defensa en profundidad. |
| Datos de negocio sin cifrado de campos | Contactos y documentos en claro dentro de la base (los secretos sí van cifrados: MFA y claves técnicas de la DIAN). | Cifrado en reposo del volumen del proveedor; respaldos ya cifrados (`scripts/backup/`). |
| Eventos de seguridad sin alertas automáticas | Un ataque se ve en la bitácora pero nadie recibe aviso. | Conectar los logs a un sistema de alertas ([endurecimiento](compliance/deployment-hardening.md)). |

## Verificar localmente

```bash
make test       # incluye pruebas de aislamiento, roles, concurrencia y asistente
make security   # gosec + govulncheck + npm audit
make fuzz       # fuzzing de Go (FUZZTIME=20s por prueba)
```
