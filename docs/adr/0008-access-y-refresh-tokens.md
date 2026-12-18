# 0008. Access token corto + refresh token rotativo

**Estado:** aceptada. Reemplaza la parte de sesión del [ADR 0006](0006-spa-y-jwt.md).

## Contexto

La versión anterior emitía un único JWT de 12 horas guardado en `localStorage`. Si alguien lo robaba (XSS, equipo compartido, extensión maliciosa), servía hasta vencer y no había forma de revocarlo salvo desactivar al usuario. Cerrar sesión solo borraba el token del navegador.

La demo pública sirve la web desde GitHub Pages y la API desde Render: dominios distintos. Las cookies entre sitios (`SameSite=None`) las bloquean Safari y, cada vez más, Chrome.

## Decisión

- **Access token:** JWT HS256 de 15 minutos con `sid` (id de sesión). El cliente lo guarda solo en memoria.
- **Refresh token:** 256 bits aleatorios, opacos. En la base solo se guarda su SHA-256. Se envía únicamente a `/auth/refresh` y `/auth/logout`.
- **Rotación en cada uso** y **detección de reutilización**: presentar un refresh token ya usado revoca toda la familia (RFC 9700 §4.14.2).
- **Caducidad doble:** 24 h sin uso y 7 días de vida máxima por sesión.
- **Revocación efectiva:** el middleware comprueba que la sesión del `sid` siga activa, así un logout invalida también el access token vigente.
- En la web el refresh token va en `sessionStorage`; en la app, en Keychain/Keystore (`expo-secure-store`).
- El dominio (`platform/session.Manager`) depende de interfaces (`Store`, `Clock`); `PGStore` es la implementación con PostgreSQL.

## Alternativas

- **JWT largo sin estado (lo anterior):** simple, pero irrevocable.
- **Sesión opaca en cada petición (sin JWT):** revocación trivial, pero una consulta extra por petición sin ventaja real frente a comprobar el `sid`.
- **Refresh token en cookie `HttpOnly`:** inmune a XSS, la mejor opción cuando web y API comparten dominio. No funciona de forma fiable entre GitHub Pages y Render. Queda como mejora para despliegues con Docker + nginx (mismo origen), donde además no haría falta CORS.

## Consecuencias

- Un token robado sirve como máximo 15 minutos, o hasta el siguiente uso legítimo del refresh token, que dispara la revocación.
- Una consulta indexada extra por petición (`refresh_tokens` por `family_id`). Aceptable frente a la ganancia.
- Los clientes deben renovar con una sola petición en vuelo: dos rotaciones simultáneas del mismo token se interpretan como robo.
- La tabla `refresh_tokens` crece con cada renovación; se purgan los vencidos al arrancar.
