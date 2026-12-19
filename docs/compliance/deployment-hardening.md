# Endurecimiento del despliegue

Lista de verificación para poner Órbita en producción. Lo marcado **(auto)** lo hace o lo verifica el propio código; lo demás depende de quien opere el servicio.

## Configuración de la API

- [ ] `APP_ENV=production` **(auto)**: al arrancar rechaza `DEMO_MODE`, secretos de ejemplo, `DATA_ENCRYPTION_KEY` igual a `JWT_SECRET`, CORS `*` o `http://` no local, access tokens de más de 1 hora y un proveedor de IA por `http://` público.
- [ ] `JWT_SECRET`, `DATA_ENCRYPTION_KEY` y `POSTGRES_PASSWORD` generados con `openssl rand -base64 48`, distintos entre sí y guardados en el gestor de secretos.
- [ ] `ALLOW_SIGNUP=false` si el servicio no es de registro abierto.
- [ ] `TRUST_PROXY=true` solo detrás de un proxy propio que agregue `X-Forwarded-For` (compose y Render ya lo hacen).
- [ ] `AUDIT_RETENTION_DAYS` acorde con la política de retención (730 por defecto).
- [ ] Activar **Exigir verificación en dos pasos a dueños y administradores** en cada empresa.

## Contenedores y red (compose.yaml) **(auto)**

- [x] API en imagen distroless, usuario `nonroot`, sistema de archivos de solo lectura, `cap_drop: ALL`, `no-new-privileges`, límites de memoria y procesos.
- [x] nginx sin privilegios, solo lectura con `tmpfs` para caché, mismas restricciones.
- [x] PostgreSQL sin puertos publicados, autenticación SCRAM-SHA-256, límites de memoria y procesos.
- [x] Logs con rotación (10 MB × 5).
- [ ] TLS en el proxy de entrada (Caddy o el balanceador del proveedor) y descomentar HSTS en `frontend/security-headers.conf`.

## Cabeceras **(auto)**

API: `Content-Security-Policy: default-src 'none'`, `X-Frame-Options: DENY`, `X-Content-Type-Options`, `Referrer-Policy: no-referrer`, `Permissions-Policy`, `Cross-Origin-Opener-Policy`, `Cross-Origin-Resource-Policy`, `Cache-Control: no-store` y HSTS cuando la petición llega por TLS. Web: CSP estricta (por cabecera con nginx, por `<meta>` en GitHub Pages), sin scripts ni fuentes de terceros.

## Datos

- [ ] Respaldo diario con `scripts/backup/backup.sh` hacia otra región o proveedor; clave en el gestor de secretos.
- [ ] Prueba de restauración mensual con `scripts/backup/restore-test.sh` y registro del resultado.
- [ ] Cifrado en reposo del disco de la base (opción del proveedor).
- [ ] Completar dirección y teléfono del responsable en `frontend/src/lib/author.ts` (`legal`), exigidos por el Decreto 1074 de 2015.

## Monitoreo

- [ ] Enviar los logs JSON a un sistema centralizado (Grafana Loki, Better Stack, Datadog…) con retención acorde a la política.
- [ ] Alertas sobre eventos `category=security` con nivel `warn`: `refresh_reuse_detected`, `mfa_locked` y ráfagas de `login_failed`.
- [ ] Monitor externo de `/api/health`.

## GitHub

- [ ] Protección de la rama `main`: PR obligatorio, CI requerido (`backend`, `frontend`, `mobile`, `secrets`, `CodeQL`), sin push forzado.
- [ ] Secret scanning y push protection activos (gratis en repositorios públicos).
- [ ] Dependabot alerts y security updates activos.
- [ ] MFA obligatoria para las cuentas con acceso de escritura.
- [ ] Firma de commits (opcional, recomendado).

## Antes de cada versión

- [ ] CI en verde en `main`.
- [ ] Sin vulnerabilidades altas o críticas abiertas fuera de plazo.
- [ ] Declaración de aplicabilidad y registro de riesgos al día.
