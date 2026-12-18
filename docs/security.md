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
| **Suplantación** | Robo o falsificación de sesión | JWT HS256 con algoritmo fijo (`alg: none` y otros rechazados), emisor y expiración obligatorios, secreto de ≥32 caracteres exigido al arrancar. Contraseñas con bcrypt costo 12. Mismo tiempo de respuesta exista o no el correo (evita enumeración). Rate limit de 10 intentos/5 min por IP. |
| **Manipulación** | Cambiar totales, precios o stock desde el cliente | Los totales los calcula PostgreSQL; el stock solo cambia por movimientos trazables; las transiciones de estado se validan en el servidor dentro de transacciones con bloqueo de fila. |
| **Repudio** | "Yo no anulé esa factura" | `audit_log` registra usuario, acción, entidad y resumen en cada cambio relevante. |
| **Divulgación** | Ver datos de otra empresa (IDOR) | `tenant_id` del token en cada consulta; `EnsureOwned` en cada ID referenciado; 404 idéntico para "no existe" y "es de otra empresa". Errores genéricos al cliente, detalle solo en logs. |
| **Denegación de servicio** | Cuerpos enormes, peticiones lentas, abuso del LLM | Límite de 1 MB por petición, `ReadHeaderTimeout`/`ReadTimeout`/`WriteTimeout`, paginación con máximo 200, topes de historial y rondas en el asistente. |
| **Elevación de privilegios** | Un vendedor se vuelve admin, o un viewer escribe | El rol se relee de la base en cada petición (no se confía en el del token); `writeGuard` central para viewer; nadie puede asignarse ni asignar el rol owner, ni modificarse a sí mismo. |

## Controles por capa

**HTTP**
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

**Asistente de IA**: ver la tabla de riesgos en [ai-assistant.md](ai-assistant.md#seguridad).

## Limitaciones conocidas y hoja de ruta

Se documentan con honestidad para que nadie las descubra en producción:

| Limitación | Riesgo | Mejora prevista |
| --- | --- | --- |
| El token se guarda en `localStorage` | Un XSS podría robarlo. Mitigado por la CSP estricta y por no renderizar HTML de usuario (el Markdown del asistente no permite HTML crudo). | Cookie `HttpOnly; Secure; SameSite=Strict` + token CSRF. |
| Sin refresh tokens ni revocación de tokens individuales | Un token robado vale hasta que expira (12 h), salvo que se desactive el usuario. | Sesiones en base de datos con revocación. |
| Rate limit en memoria | No se comparte entre réplicas. | Redis o rate limit en el proxy. |
| Sin MFA | Contraseña como único factor. | TOTP para owner/admin. |
| El registro responde 409 si el correo ya existe | Permite saber si un correo tiene cuenta (limitado por el rate limit). | Respuesta uniforme + verificación por correo. |
| Sin bloqueo de cuenta por intentos fallidos | Solo se limita por IP. | Bloqueo temporal por cuenta. |
| Sin Row-Level Security en PostgreSQL | El aislamiento depende del código de la aplicación (cubierto por pruebas). | Políticas RLS con `SET app.tenant_id` como defensa en profundidad. |
| Sin cifrado de campos | Datos sensibles en claro dentro de la base. | Cifrado en reposo del volumen y de respaldos. |

## Verificar localmente

```bash
make test       # incluye pruebas de aislamiento, roles, concurrencia y asistente
make security   # gosec + govulncheck + npm audit
```
