# Contribuir

1. Lee [AGENTS.md](AGENTS.md): resume la arquitectura y las reglas que no se rompen (aislamiento multi-tenant, dinero en `numeric`, stock por movimientos).
2. Prepara el entorno con [docs/development.md](docs/development.md).
3. Crea una rama desde `main` con un nombre descriptivo (`feat/compras`, `fix/redondeo-iva`).
4. Haz el cambio con sus pruebas. Toda funcionalidad nueva necesita prueba de integración, incluida una de aislamiento entre empresas.
5. Antes de abrir el PR: `make lint`, `make test` y `make security` en verde, y la lista de [`orbita-pre-merge`](.claude/skills/orbita-pre-merge/SKILL.md).
6. Actualiza la documentación afectada (`docs/api.md`, un ADR si tomaste una decisión de diseño) y agrega una línea en `CHANGELOG.md`.

## Mensajes de commit

Formato [Conventional Commits](https://www.conventionalcommits.org/es/): `feat(sales): notas crédito`, `fix(inventory): bloqueo en ajustes`, `docs: guía de despliegue`.
