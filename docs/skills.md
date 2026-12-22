# Skills para agentes de IA

El repositorio incluye *skills*: carpetas con instrucciones (`SKILL.md`, a veces con referencias y scripts) que un agente de programación carga cuando la tarea lo amerita. Viven en `.claude/skills/` y funcionan con Claude Code; otros agentes compatibles con el formato (Codex, Cursor, etc.) pueden enlazarlas con el CLI de [skills.sh](https://skills.sh).

Las reglas generales del proyecto para cualquier agente están en [AGENTS.md](../AGENTS.md).

## Skills externas (de skills.sh)

Instaladas con `npx skills add <fuente>@<skill> -a claude-code`. Las versiones exactas (commit y hash) quedan fijadas en [`skills-lock.json`](../skills-lock.json).

| Skill | Fuente | Para qué se usa en Órbita |
| --- | --- | --- |
| `golang-security` | [samber/cc-skills-golang](https://skills.sh/samber/cc-skills-golang/golang-security) | Revisión y escritura segura de Go: inyección, secretos, cabeceras, STRIDE/DREAD, `gosec` y `govulncheck`. Se aplicó al backend: 0 hallazgos. |
| `golang-error-handling` | [samber/cc-skills-golang](https://skills.sh/samber/cc-skills-golang/golang-error-handling) | Envolver errores, `errors.Is/As`, tipos de error, logging con `slog`. |
| `golang-testing` | [samber/cc-skills-golang](https://skills.sh/samber/cc-skills-golang/golang-testing) | Pruebas de tabla, integración, `-race`, fuzzing, cobertura. |
| `golang-stretchr-testify` | [samber/cc-skills-golang](https://skills.sh/samber/cc-skills-golang/golang-stretchr-testify) | `assert` frente a `require`, suites y `testify/mock` (expectativas, matchers, `AssertExpectations`). Se aplicó a las pruebas unitarias y a los mocks de sesión, identidad y asistente. |
| `golang-code-style` | [samber/cc-skills-golang](https://skills.sh/samber/cc-skills-golang/golang-code-style) | Estilo idiomático de Go. |
| `supabase-postgres-best-practices` | [supabase/agent-skills](https://skills.sh/supabase/agent-skills/supabase-postgres-best-practices) | Diseño de tablas, índices, tipos y consultas en PostgreSQL (sirve para cualquier Postgres, no solo Supabase). |
| `security-review` | [getsentry/skills](https://skills.sh/getsentry/skills/security-review) | Auditoría de seguridad general (OWASP, autenticación, cadena de suministro, IA). |
| `vercel-react-best-practices` | [vercel-labs/agent-skills](https://skills.sh/vercel-labs/agent-skills/vercel-react-best-practices) | Rendimiento en React: evitar cascadas de peticiones, tamaño del bundle, re-renders. |
| `web-design-guidelines` | [vercel-labs/agent-skills](https://skills.sh/vercel-labs/agent-skills/web-design-guidelines) | Revisión de UI contra pautas de accesibilidad y UX. |
| `frontend-design` | [anthropics/skills](https://skills.sh/anthropics/skills/frontend-design) | Dirección visual con intención; se usó para definir el sistema visual de Órbita. |
| `webapp-testing` | [anthropics/skills](https://skills.sh/anthropics/skills/webapp-testing) | Pruebas de la interfaz con Playwright y capturas de pantalla. |
| `docker-compose-patterns` | [docker/skills](https://skills.sh/docker/skills/docker-compose-patterns) | `compose.yaml`: healthchecks, dependencias, volúmenes, secretos. |

### Revisión de seguridad de las skills

Una skill se ejecuta con los permisos del agente, así que se revisaron antes de incluirlas: se leyeron sus scripts (`verify-compose.sh`, `with_server.py` y los ejemplos de Playwright) y se buscaron patrones peligrosos (descargas ejecutadas con `curl | sh`, lectura de credenciales, envío de datos, instrucciones para ignorar reglas). Las únicas coincidencias fueron ejemplos educativos dentro de material de seguridad.

Antes de actualizar, vuelve a revisar el diff:

```bash
npx skills update -p       # actualiza las skills del proyecto según skills-lock.json
git diff .claude/skills    # revisa qué cambió antes de hacer commit
```

## Skills propias del proyecto

Escritas para Órbita; codifican sus reglas de arquitectura y seguridad para que un agente no tenga que deducirlas.

| Skill | Cuándo se activa |
| --- | --- |
| [`orbita-new-module`](../.claude/skills/orbita-new-module/SKILL.md) | Agregar un módulo de negocio completo: migración, backend con aislamiento multi-tenant, pruebas, pantalla y docs. |
| [`orbita-ai-tool`](../.claude/skills/orbita-ai-tool/SKILL.md) | Darle al asistente una capacidad de consulta nueva, manteniendo solo lectura y tenant fijado por el servidor. |
| [`orbita-pre-merge`](../.claude/skills/orbita-pre-merge/SKILL.md) | Al terminar cualquier cambio: lint, pruebas, seguridad y lista de revisión. |

## Agregar más skills

```bash
npx skills find <tema>                         # buscar en skills.sh
npx skills add <dueño/repo>@<skill> -a claude-code
```

Revisa el contenido antes de hacer commit y agrega una fila a la tabla de arriba.
