# Despliegue

## Requisitos

- Un servidor Linux con Docker y Docker Compose v2 (2 vCPU y 2 GB de RAM sobran para una pyme; con Ollama local, 8 GB o más y, si es posible, GPU). Para más de 50 personas simultáneas, ver [escalabilidad](scaling.md).
- Un dominio apuntando al servidor, si se expone a internet.

## Primera instalación

```bash
git clone https://github.com/lfposadac/orbita-erp.git && cd orbita-erp
cp .env.example .env
```

Edita `.env`:

| Variable | Obligatoria | Descripción |
| --- | :-: | --- |
| `POSTGRES_PASSWORD` | ✓ | Clave de la base de datos |
| `JWT_SECRET` | ✓ | Mínimo 32 caracteres. Genera uno con `openssl rand -base64 48`. Cambiarlo cierra todas las sesiones. |
| `WEB_PORT` | | Puerto publicado (8080 por defecto) |
| `TZ` | | Zona horaria para "hoy", vencimientos y reportes (`America/Bogota`) |
| `ALLOW_SIGNUP` | | `false` en instalaciones de una sola empresa: nadie externo puede registrarse |
| `TRUST_PROXY` | | `true` solo detrás de un proxy propio (nginx, Caddy, Render): toma la IP real de la última entrada de `X-Forwarded-For`. Ya viene en `true` en `compose.yaml` |
| `CORS_ORIGINS` | | Orígenes permitidos separados por coma, si el frontend se sirve desde otro dominio |
| `DEMO_MODE` | | `true` recrea la empresa demo en cada arranque. Nunca en producción |
| `ACCESS_TOKEN_TTL` | | Vida del access token JWT (`15m`) |
| `REFRESH_TOKEN_TTL` | | Un refresh token caduca si no se usa en este tiempo (`24h`) |
| `SESSION_MAX_TTL` | | Vida máxima de una sesión aunque se renueve (`168h`) |
| `AI_BASE_URL`, `AI_MODEL`, `AI_API_KEY`, `AI_TIMEOUT` | | Asistente de IA; ver [ai-assistant.md](ai-assistant.md) |
| `AI_MAX_CONCURRENT` | | Llamadas simultáneas al proveedor de IA por instancia (`8`) |
| `DATABASE_URL` | | La arma `compose.yaml`. Acepta `pool_max_conns=N` para el pool de conexiones (por defecto 4 o el número de CPU) |

```bash
docker compose up -d --build
docker compose ps            # db, api y web deben quedar "healthy"
```

La API aplica las migraciones sola al arrancar. Para cargar la empresa demo: `docker compose run --rm api /seed`.

## HTTPS

El contenedor `web` escucha en HTTP. En producción ponlo detrás de un proxy con TLS. Con [Caddy](https://caddyserver.com) los certificados son automáticos:

```
# /etc/caddy/Caddyfile
erp.tuempresa.com {
    reverse_proxy localhost:8080
    header Strict-Transport-Security "max-age=31536000; includeSubDomains"
}
```

Y publica `web` solo en localhost: `WEB_PORT=127.0.0.1:8080`.

## Respaldos

`scripts/backup/` trae dos scripts probados:

```bash
# Clave de respaldos (una vez; guárdala en el gestor de secretos y en un segundo lugar)
openssl rand -base64 48 > /etc/orbita/backup.key && chmod 400 /etc/orbita/backup.key

# Respaldo cifrado (AES-256), con suma SHA-256 y retención de 30 días. Prográmalo con cron.
BACKUP_DIR=/srv/orbita/backups BACKUP_KEY_FILE=/etc/orbita/backup.key \
  DUMP_CMD="docker compose exec -T db pg_dump -U orbita --format=custom --no-owner orbita" \
  scripts/backup/backup.sh

# Prueba de restauración en una base temporal (no toca la de producción)
BACKUP_KEY_FILE=/etc/orbita/backup.key ADMIN_URL=postgres://postgres:...@localhost:5432/postgres \
  scripts/backup/restore-test.sh /srv/orbita/backups/orbita-<fecha>.dump.enc
```

Copia los archivos fuera del servidor (S3, Backblaze, otro equipo). Un respaldo que nunca se ha restaurado no es un respaldo: la [política de respaldos](compliance/policies/backup-recovery.md) propone RPO de 24 h, RTO de 4 h y una prueba mensual.

## Actualizar

```bash
git pull
docker compose up -d --build
```

Las migraciones nuevas se aplican al arrancar, cada una en su transacción. Haz un respaldo antes de actualizar.

## Monitoreo

- `GET /api/health` devuelve `200` si la API y la base responden; Docker lo usa como healthcheck.
- La API escribe logs JSON estructurados en stdout (`docker compose logs -f api`), listos para Loki, CloudWatch o similar.

## Variables de seguridad

| Variable | Obligatoria | Para qué |
| --- | --- | --- |
| `JWT_SECRET` | Sí | Firma de access tokens (32+ caracteres) |
| `DATA_ENCRYPTION_KEY` | En producción | Cifra los secretos de MFA (AES-256-GCM). Distinta de `JWT_SECRET`. Fuera de producción se deriva de `JWT_SECRET` |
| `APP_ENV` | Recomendada | `production` valida la configuración al arrancar |
| `AUDIT_RETENTION_DAYS` | No | Retención de la bitácora (730 por defecto; 0 = sin purga) |
| `DB_STATEMENT_TIMEOUT` | No | Corta cualquier consulta que pase de este tiempo (30 s por defecto). Las migraciones no tienen límite |
| `EINVOICE_PROVIDER` | No | Proveedor tecnológico de facturación electrónica. `none` (por defecto) genera número, CUFE y XML sin transmitirlos. Ver [facturación electrónica](einvoicing.md) |
| `METRICS_ADDR` | No | Activa las métricas de Prometheus en ese puerto (p. ej. `:9090`), aparte del público. Ver [observabilidad](observability.md) |
| `CLIENT_IP_HEADER` | Detrás de una CDN | Encabezado con la IP real que fija la plataforma y el cliente no puede falsificar (Render/Cloudflare: `True-Client-IP`). Sin él, la bitácora y los límites por IP ven la IP del proxy |

## Lista de verificación para producción

La lista completa, con contenedores, cabeceras, datos, monitoreo y GitHub, está en [compliance/deployment-hardening.md](compliance/deployment-hardening.md). Lo mínimo:

- [ ] `APP_ENV=production` y secretos únicos (`JWT_SECRET`, `DATA_ENCRYPTION_KEY`, `POSTGRES_PASSWORD`) fuera del repositorio
- [ ] HTTPS con HSTS
- [ ] `ALLOW_SIGNUP=false` si es para una sola empresa
- [ ] Respaldos automáticos cifrados y probados
- [ ] MFA exigida a dueños y administradores
- [ ] Dirección y teléfono del responsable completos en los documentos legales
- [ ] Revisar [limitaciones de seguridad conocidas](security.md#limitaciones-conocidas-y-hoja-de-ruta)

## Demo pública: Render + GitHub Pages

Así está publicada la demo de [lfposadac.github.io/orbita-erp](https://lfposadac.github.io/orbita-erp/):

| Pieza | Dónde | Cómo |
| --- | --- | --- |
| API Go + PostgreSQL | Render, plan gratuito | [`render.yaml`](../render.yaml) (Blueprint) |
| Web React | GitHub Pages, raíz | [`.github/workflows/pages.yml`](../.github/workflows/pages.yml) |
| App Expo exportada a web | GitHub Pages, `/app/` | el mismo workflow |

**API en Render**

1. En Render: **New > Blueprint**, elige el repositorio. Crea `orbita-api` (Docker, desde `backend/`) y `orbita-db` (PostgreSQL 16).
2. El blueprint genera `JWT_SECRET`, conecta `DATABASE_URL` y activa `DEMO_MODE=true`, `ALLOW_SIGNUP=false` y `CORS_ORIGINS=https://lfposadac.github.io`.
3. Con `DEMO_MODE` la API borra y recrea la empresa demo en cada arranque (unos 2 segundos), así la demo siempre queda limpia.

Límites del plan gratuito: la API se apaga tras 15 minutos sin tráfico y tarda alrededor de un minuto en despertar (la app lo avisa y espera hasta 2 minutos), y **la base de datos gratuita vence a los 30 días**. Como la demo se recrea sola, al vencer basta con crear otra base (en Render o en un proveedor con plan gratuito permanente como Neon) y cambiar `DATABASE_URL`.

**Web y app en GitHub Pages**

1. Settings > Pages > Source: **GitHub Actions**. Requiere repositorio público en el plan gratuito de GitHub.
2. Cada push a `main` que toque `frontend/` o `mobile/` compila las dos: la web React queda en la raíz (`BASE_PATH=/orbita-erp/`) y la app Expo en `/app/` (`EXPO_BASE_URL=/orbita-erp/app`). La URL de la API se toma de la variable de repositorio `API_URL` (Settings > Secrets and variables > Actions > Variables) o, si no existe, de `https://orbita-api-we9j.onrender.com`.
3. El `404.html` (copia del `index.html` de la web) permite abrir enlaces directos como `/orbita-erp/ventas?kind=invoice`. GitHub Pages solo admite un `404.html` por sitio, así que un enlace directo a una pantalla interna de la app Expo abre su inicio.
4. `VITE_ALLOW_EMBED=true` y `EXPO_PUBLIC_ALLOW_EMBED=true` permiten mostrar la demo dentro de simuladores de teléfono y portafolios (por defecto se bloquea; ver [frontend.md](frontend.md#seguridad-en-el-cliente)).
5. La CSP va como `<meta>` en el HTML, porque GitHub Pages no permite cabeceras propias.
