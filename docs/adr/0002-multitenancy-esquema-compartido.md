# 0002. Multiempresa con esquema compartido y `tenant_id`

**Estado:** aceptada

## Contexto

Órbita debe poder venderse como SaaS (muchas empresas en una instalación) y también instalarse para una sola empresa.

## Decisión

Todas las empresas comparten tablas; cada fila de negocio lleva `tenant_id`. El tenant sale siempre del token autenticado. Cada ID que el cliente envía como referencia se verifica contra el tenant con `httpx.EnsureOwned`. Las pruebas de integración intentan cruzar datos entre empresas.

## Alternativas

- **Base de datos por empresa:** aislamiento máximo, pero migraciones, conexiones y respaldos se multiplican por N.
- **Esquema de PostgreSQL por empresa:** punto medio, pero las migraciones siguen siendo por esquema y los reportes globales se complican.

## Consecuencias

- Operación simple: una migración, un respaldo, un pool de conexiones.
- El aislamiento depende de que el código filtre siempre. Lo protegen la convención, `EnsureOwned`, las pruebas y la revisión. Como defensa en profundidad está prevista Row-Level Security de PostgreSQL ([roadmap](../roadmap.md)).
- Un 404 idéntico para "no existe" y "es de otra empresa" evita revelar qué IDs existen.
