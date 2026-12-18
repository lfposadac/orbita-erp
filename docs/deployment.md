# Despliegue

## Requisitos

- Un servidor Linux con Docker y Docker Compose v2 (2 vCPU y 2 GB de RAM sobran para una pyme; con Ollama local, 8 GB o más y, si es posible, GPU).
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
| `TOKEN_TTL` | | Duración de la sesión (`12h`) |
| `AI_BASE_URL`, `AI_MODEL`, `AI_API_KEY`, `AI_TIMEOUT` | | Asistente de IA; ver [ai-assistant.md](ai-assistant.md) |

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

```bash
# respaldo comprimido con fecha
docker compose exec -T db pg_dump -U orbita -Fc orbita > orbita-$(date +%F).dump

# restaurar en una base vacía
docker compose exec -T db pg_restore -U orbita -d orbita --clean --if-exists < orbita-2026-12-18.dump
```

Prográmalo con cron y copia los archivos fuera del servidor (S3, Backblaze, otro equipo). Un respaldo que nunca se ha restaurado no es un respaldo: pruébalo.

## Actualizar

```bash
git pull
docker compose up -d --build
```

Las migraciones nuevas se aplican al arrancar, cada una en su transacción. Haz un respaldo antes de actualizar.

## Monitoreo

- `GET /api/health` devuelve `200` si la API y la base responden; Docker lo usa como healthcheck.
- La API escribe logs JSON estructurados en stdout (`docker compose logs -f api`), listos para Loki, CloudWatch o similar.

## Lista de verificación para producción

- [ ] `JWT_SECRET` y `POSTGRES_PASSWORD` únicos y fuertes, fuera del repositorio
- [ ] HTTPS con HSTS
- [ ] `ALLOW_SIGNUP=false` si es para una sola empresa
- [ ] Puerto de PostgreSQL no publicado (el `compose.yaml` no lo publica)
- [ ] Respaldos automáticos probados
- [ ] Usuario demo eliminado o sin seed en producción
- [ ] Revisar [limitaciones de seguridad conocidas](security.md#limitaciones-conocidas-y-hoja-de-ruta)
