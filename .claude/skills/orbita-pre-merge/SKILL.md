---
name: orbita-pre-merge
description: Lista de verificación antes de dar por terminado un cambio en Órbita o abrir un pull request (pruebas, seguridad, lint, documentación). Úsala al terminar cualquier tarea de código en este repositorio.
---

# Verificación antes de integrar

Ejecuta todo y corrige lo que falle antes de reportar el trabajo como terminado. Si algo no se puede ejecutar en el entorno (por ejemplo, no hay PostgreSQL), dilo explícitamente en el resumen en vez de omitirlo en silencio.

## Comandos

```bash
make lint       # gofmt, go vet, eslint, tsc, contrato OpenAPI al día
make test       # requiere PostgreSQL: make db
make security   # gosec, govulncheck, npm audit
make test-web   # Vitest: cliente de la API, web y app
cd frontend && npm run build
```

## Revisión manual

**Aislamiento y permisos**
- [ ] Cada consulta nueva filtra por `tenant_id` del `Principal`.
- [ ] Cada ID que llega del cliente y se referencia pasa por `httpx.EnsureOwned`.
- [ ] Hay una prueba de aislamiento entre empresas para lo nuevo.
- [ ] Las acciones de escritura se ocultan en la UI para `viewer` y el backend las rechaza.

**Datos**
- [ ] Cambios de esquema en una migración nueva; ninguna migración existente editada.
- [ ] Dinero en `numeric`, nunca `float` en SQL.
- [ ] Operaciones dependientes de estado dentro de transacción con `FOR UPDATE`.

**Seguridad** (skills `golang-security` y `security-review`)
- [ ] SQL parametrizado; sin concatenar entrada del usuario.
- [ ] Errores al cliente sin detalles internos.
- [ ] Sin secretos en código, logs ni commits.

**Frontend** (skills `vercel-react-best-practices` y `web-design-guidelines`)
- [ ] Consultas independientes en paralelo (`useQueries`), no en cascada.
- [ ] Invalidación de las claves de TanStack Query afectadas.
- [ ] Campos con etiqueta, foco visible, textos en español con mayúscula inicial.
- [ ] Si cambió una ruta o una respuesta de la API, se actualizó `docs/openapi.yaml` y se regeneraron los tipos (`make api-types`); nada de tipos de la API escritos a mano.
- [ ] Si cambió `frontend/src/lib/format.ts`, la copia en `mobile/src/lib/` quedó igual.
- [ ] App móvil: `cd mobile && npm run lint && npm run typecheck`.

**Privacidad y cumplimiento** (ver `docs/compliance/`)
- [ ] Ningún SDK, cookie, píxel o servicio de terceros nuevo en web o app; si algo se guarda en el navegador, está en `frontend/src/lib/storage.ts`.
- [ ] Un dato personal nuevo está en `docs/compliance/data-inventory.md`, en la exportación `/me/export` y se borra con el usuario o la empresa.
- [ ] La bitácora (`h.Audit`) guarda identificadores, no nombres, correos ni notas.
- [ ] Si cambió un control de seguridad, se actualizó `statement-of-applicability.md`; si cambió un documento legal de forma sustancial, se subió la versión en backend y frontend.
- [ ] Sin afirmaciones que el código no pueda respaldar («100 % seguro», «certificado», clientes o cifras inventadas).

**Accesibilidad**
- [ ] Contraste AA (texto 4,5:1, bordes de controles 3:1), objetivos de 24 px, todo operable con teclado, imágenes con `alt`.

**Documentación**
- [ ] `docs/api.md` actualizado si cambió la API.
- [ ] ADR nuevo si hubo una decisión de diseño relevante.
- [ ] `CHANGELOG.md` con una línea en "Sin publicar".
