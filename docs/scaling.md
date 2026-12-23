# Escalabilidad: de 10 a 1.000 personas

Cómo desplegar Órbita según cuántas personas lo usan **al mismo tiempo**, con números medidos y no supuestos. Al final están los cambios de código que ya se hicieron para escalar y los que faltan por encima de 500 personas.

## Qué se midió

Prueba de carga con [`loadtest/run.sh`](../loadtest/run.sh) (reproducible) sobre la demo inflada con [`loadtest/bulk.sql`](../loadtest/bulk.sql) a un volumen de pyme grande: **20.000 contactos, 265.000 documentos y 620.000 líneas** (237 MB).

Equipo: **2 vCPU y 8 GB de RAM compartidos por la API, PostgreSQL 16 y el generador de carga**. Es un escenario pesimista: en producción la base va en otra máquina y el generador no existe.

| Operación | Concurrencia | Rendimiento | Latencia p50 / p99 |
| --- | ---: | ---: | ---: |
| Lista de facturas (50 filas) | 10 | 1.567 req/s | 6 ms / 11 ms |
| Lista de facturas (50 filas) | 100 | 1.421 req/s | 66 ms / 104 ms |
| Búsqueda de contactos | 100 | 1.476 req/s | 67 ms / 83 ms |
| Tablero (con caché) | 10 | 7.240 req/s | 1 ms / 4 ms |
| Tablero (con caché) | 300 | 7.710 req/s | 40 ms / 51 ms |
| Tablero sin caché (cálculo completo) | 1 | — | ~100 ms |
| Crear actividad (escritura) | 50 | 2.600 req/s | 19 ms / 26 ms |

Cada petición pasa por la autenticación completa: validar el JWT, comprobar que la sesión siga activa y releer rol y estado del usuario.

**Lo que encontró la prueba:** antes de estos cambios el tablero se recalculaba en cada visita y con 100 personas abriéndolo a la vez daba **13 req/s y 7 segundos de espera**. Se corrigió con una caché por empresa y un índice parcial (ver abajo).

## Modelo de carga

Una persona trabajando en el ERP (navegar, buscar, abrir documentos, guardar) genera en promedio **una petición cada 10 segundos**, con picos de 3 veces (inicio de jornada, cierre de mes). La renovación del token suma una petición cada 15 minutos: despreciable.

| Personas simultáneas | Promedio | Pico | Capacidad medida en 2 vCPU | Margen |
| ---: | ---: | ---: | ---: | ---: |
| 10 | 1 req/s | 3 req/s | ~1.400 req/s | enorme |
| 50 | 5 req/s | 15 req/s | ~1.400 req/s | enorme |
| 100 | 10 req/s | 30 req/s | ~1.400 req/s | ~45× |
| 500 | 50 req/s | 150 req/s | ~1.400 req/s | ~9× |
| 1.000 | 100 req/s | 300 req/s | ~1.400 req/s | ~4,5× |

Conclusión: **el rendimiento puro no es el problema hasta 1.000 personas**; una sola instancia aguanta. Lo que cambia con el tamaño es la **disponibilidad** (que no se caiga), la **operación** (respaldos, monitoreo, despliegues sin cortes) y dos cuellos de botella que no dependen del código: **la base de datos** y **el proveedor de IA**.

## Arquitectura por tamaño

### 10 personas: un servidor

```mermaid
flowchart LR
  U[Usuarios] -->|HTTPS| C[Caddy] --> W[web nginx] --> A[API Go]
  A --> D[(PostgreSQL)]
```

- **Infraestructura:** una VM con Docker Compose (`compose.yaml` tal cual): 1 vCPU y 2 GB de RAM. Caddy delante para HTTPS automático.
- **Base de datos:** en el mismo servidor.
- **Respaldos:** `pg_dump` diario por cron, copiado fuera del servidor. Probar una restauración.
- **IA:** proveedor en la nube (OpenAI, Groq…); Ollama local no cabe en 2 GB.
- **No uses** el plan gratuito de Render para usuarios reales: la API se duerme y la base gratuita vence a los 30 días.
- **Si se cae:** se pierde el servicio hasta reiniciar la VM. Aceptable para un equipo pequeño.

### 50 personas: un servidor más holgado

- **Infraestructura:** la misma topología, en una VM de **2 vCPU y 4 GB**.
- **Pool de conexiones:** `DATABASE_URL=...?pool_max_conns=10` (por defecto pgx usa 4 o el número de CPU).
- **Respaldos automáticos** fuera del servidor con retención de 30 días, más instantáneas del disco.
- **Monitoreo:** chequeo externo de `GET /api/health` cada minuto con alerta (UptimeRobot, Better Stack…).
- **Seguridad:** `ALLOW_SIGNUP=false` si es una sola empresa, `TRUST_PROXY=true` detrás de Caddy/nginx.

### 100 personas: base de datos gestionada

```mermaid
flowchart LR
  U[Usuarios] -->|HTTPS| LB[Proxy / LB] --> A[API Go<br/>2 vCPU]
  A --> D[(PostgreSQL gestionado<br/>2 vCPU · 4 GB · PITR)]
  A -.-> L[Proveedor IA]
```

- **API:** una instancia de 2 vCPU y 2 GB (VM o contenedor gestionado: Render, Fly.io, Cloud Run, ECS).
- **PostgreSQL gestionado** (RDS, Cloud SQL, Neon, Render, Supabase) de 2 vCPU y 4 GB, con **recuperación a un punto en el tiempo (PITR)**: el dato es lo más valioso; que lo opere alguien especializado.
- **Frontend estático** en un CDN (Cloudflare Pages, S3 + CloudFront) o el contenedor nginx.
- **Logs centralizados:** la API ya escribe JSON estructurado; mándalo a Loki, CloudWatch o Better Stack.
- **IA:** `AI_MAX_CONCURRENT` según la cuota del proveedor (por defecto 8 llamadas simultáneas por instancia).

### 500 personas: alta disponibilidad

```mermaid
flowchart LR
  U[Usuarios] --> CDN[CDN<br/>web estática] 
  U -->|/api| LB[Balanceador]
  LB --> A1[API 1] & A2[API 2]
  A1 & A2 --> R[(Redis<br/>límites compartidos)]
  A1 & A2 --> D[(PostgreSQL gestionado<br/>4 vCPU · 8 GB · PITR<br/>réplica en espera)]
  A1 & A2 -.-> L[Proveedor IA]
```

- **Dos réplicas de la API** detrás de un balanceador. No es por rendimiento (una sola aguanta), es para **no caerse** si una falla y para **desplegar sin cortes** (de una en una).
- **PostgreSQL de 4 vCPU y 8 GB** con réplica en espera (*standby*) en otra zona para conmutación automática.
- **Conexiones:** `réplicas × pool_max_conns` debe quedar por debajo de `max_connections` de PostgreSQL (100 por defecto) con margen. Con 2 réplicas × 20 sobra. Si se agregan muchas réplicas, PgBouncer en modo *transaction* (en pgx, `default_query_exec_mode=simple_protocol` o PgBouncer ≥ 1.21).
- **Cambio de código necesario: límites compartidos.** Hoy los límites de intentos de login, de fallos por cuenta y de preguntas al asistente viven en la memoria de cada réplica: con 2 réplicas, el límite efectivo es el doble. Hay que moverlos a Redis (o a una tabla en PostgreSQL). Ver [pendientes](#pendientes-para-escalar-más).
- **Alertas:** latencia p95, tasa de 5xx, CPU y conexiones de la base, espacio en disco.
- **Prueba de carga** con `loadtest/run.sh` contra el entorno real antes de salir a producción.

### 1.000 personas: escalado automático y réplica de lectura

```mermaid
flowchart LR
  U[Usuarios] --> CDN[CDN + WAF]
  U -->|/api| LB[Balanceador + WAF]
  LB --> AS[API: 2 a 4 réplicas<br/>autoescala por CPU]
  AS --> R[(Redis)]
  AS -->|escrituras y operación| P[(PostgreSQL primario<br/>4-8 vCPU · 16 GB)]
  AS -->|tablero, reportes, asistente| RR[(Réplica de lectura)]
  P -.replicación.-> RR
  AS -.-> L[Proveedor IA<br/>cuota dedicada]
  AS --> O[Métricas y trazas<br/>OpenTelemetry]
```

- **API con autoescalado** entre 2 y 4 réplicas según CPU (las réplicas no guardan estado: la sesión vive en el JWT y en `refresh_tokens`, así que cualquier réplica atiende a cualquiera).
- **PostgreSQL de 4 a 8 vCPU y 16 GB** + **réplica de lectura** para lo analítico (tablero, reportes, asistente), que así no compite con facturar.
- **WAF** delante (Cloudflare, AWS WAF) contra bots y abuso.
- **Observabilidad:** métricas (Prometheus/Grafana o el servicio del proveedor) y trazas con OpenTelemetry para ver qué consulta frena qué pantalla.
- **IA:** el cuello de botella real. 1.000 personas pueden generar decenas de preguntas por minuto y cada una tarda segundos. Hace falta cuota dedicada con el proveedor, límites por empresa según su plan y, si el volumen lo justifica, un modelo propio (vLLM) en GPU.
- **Recuperación ante desastres:** respaldos en otra región y un simulacro de restauración al trimestre.

### Resumen

| Personas | API | PostgreSQL | Extras | Cambios de código |
| ---: | --- | --- | --- | --- |
| 10 | 1 VM 1 vCPU · 2 GB (todo junto) | En la misma VM | Caddy, `pg_dump` diario | Ninguno |
| 50 | 1 VM 2 vCPU · 4 GB (todo junto) | En la misma VM | Respaldos fuera, monitoreo de salud | Ninguno |
| 100 | 1 instancia 2 vCPU | Gestionado 2 vCPU · 4 GB, PITR | CDN, logs centralizados | Ninguno |
| 500 | 2 réplicas + balanceador | Gestionado 4 vCPU · 8 GB, standby | Redis, alertas | Límites compartidos en Redis |
| 1.000 | 2–4 réplicas con autoescalado | 4–8 vCPU · 16 GB + réplica de lectura | WAF, OpenTelemetry, cuota IA | Límites en Redis, consultas analíticas a la réplica |

Cotiza los tamaños en tu proveedor: los precios cambian y dependen de la región. Para un SaaS con **muchas empresas pequeñas** (por ejemplo 1.000 personas repartidas en 100 empresas) la carga es más fácil que 1.000 personas en una sola: cada empresa tiene menos datos y su propio tablero en caché.

## Lo que ya está hecho para escalar

| Pieza | Por qué importa |
| --- | --- |
| **API sin estado** | Sesión en el JWT + `refresh_tokens` en PostgreSQL: se agregan réplicas sin sesiones pegajosas. |
| **Migraciones con *advisory lock*** | Varias réplicas pueden arrancar a la vez sin migrar dos veces. |
| **Caché del tablero por empresa** (`platform/cache`) | 30 s de vida, coalescencia (100 personas abriendo el tablero = 1 consulta) y se invalida con cualquier escritura de la empresa. Pasó de 13 a ~7.400 req/s. Con varias réplicas, cada una tiene su caché: una escritura en la réplica A deja hasta 30 s de atraso en la B, aceptable para un tablero. |
| **Índice parcial de cartera** (`003_open_invoices_index.sql`) | Por cobrar y vencidas consultan solo las facturas abiertas, no el histórico. |
| **Paginación y límites** | Listas con máximo 200 filas por consulta; el cliente pagina. |
| **Límites del asistente** | 30 preguntas por persona cada 10 minutos y `AI_MAX_CONCURRENT` llamadas simultáneas al proveedor por réplica; por encima responde «ocupado» en lugar de encolar peticiones de hasta 90 s. |
| **Tiempos máximos** | `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, cuerpo de 1 MB: una conexión lenta no retiene recursos. |
| **Imagen pequeña** | Binario Go de ~13 MB sobre distroless, arranque en segundos: el autoescalado reacciona rápido. |

## Pendientes para escalar más

En orden de cuándo hacen falta:

1. **(500+) Límites compartidos:** mover `httpx.RateLimiter` (IP, cuenta, asistente) a Redis detrás de la misma interfaz. Es un cambio localizado gracias a que los consumidores dependen de `Allow`/`Count`.
2. **(1.000) Réplica de lectura:** un segundo pool en `server.New` para el módulo `reports` y las herramientas del asistente.
3. **(1.000+) Trabajos en segundo plano:** para los PDF por correo y la transmisión de facturas electrónicas, una cola (PostgreSQL con `SKIP LOCKED` o Redis) para no hacerlos dentro de la petición. Hoy generar la factura electrónica (número, CUFE y XML) es rápido y transaccional; la transmisión, cuando haya proveedor, es lo que debe ir a la cola ([guía](einvoicing.md#conectar-un-proveedor)).
4. **(Mucho volumen por empresa) Particionar** `documents` y `audit_log` por fecha cuando superen decenas de millones de filas.
