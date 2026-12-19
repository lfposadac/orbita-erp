# 0010. Verificación en dos pasos con TOTP y secretos cifrados

**Estado:** aceptada

## Contexto

La contraseña era el único factor. ISO/IEC 27002 8.5 y SOC 2 CC6.1 piden autenticación fuerte, sobre todo para cuentas privilegiadas. Órbita no envía correos ni SMS y no debe depender de un proveedor externo.

## Decisión

- **TOTP (RFC 6238)**, compatible con cualquier app autenticadora, implementado en `platform/mfa` (~120 líneas, sin dependencias) y probado con los vectores del Apéndice B del RFC. SHA-1 porque es lo que soportan todas las apps; en HMAC sigue siendo seguro.
- Ventana de ±1 paso (±30 s), comparación en tiempo constante y **anti-repetición**: se guarda el último paso usado y un código no se acepta dos veces.
- **Login en dos pasos**: si la cuenta tiene MFA, `/auth/login` devuelve un token intermedio de 5 minutos con audiencia `orbita-mfa`. El access token normal lleva la audiencia `orbita-api`, así que el intermedio no abre la API. `/auth/mfa` lo canjea con un código.
- **5 intentos por usuario cada 15 minutos** (un millón de combinaciones hace inviable adivinar).
- **10 códigos de recuperación** de un solo uso, mostrados una vez y guardados como SHA-256.
- **Secreto cifrado en reposo** con AES-256-GCM (`platform/secretbox`), clave `DATA_ENCRYPTION_KEY` distinta de `JWT_SECRET` y el id del usuario como dato asociado.
- **Política por empresa**: `require_mfa_admins` exige MFA a dueños y administradores; hasta activarla, la API solo les permite configurarla (`403` con `code: mfa_setup_required`).
- Activar o desactivar MFA y cambiar la contraseña cierran las demás sesiones.

## Alternativas descartadas

- **WebAuthn / passkeys**: más resistentes al phishing, pero requieren dominio estable y más interfaz; queda como siguiente paso.
- **SMS o correo**: dependen de proveedores, cuestan y el SMS es vulnerable a SIM swapping.

## Consecuencias

- Perder `DATA_ENCRYPTION_KEY` obliga a quienes tengan MFA a configurarla de nuevo (los demás datos no dependen de ella).
- La app móvil soporta el segundo paso del login; la configuración inicial se hace en la web.
