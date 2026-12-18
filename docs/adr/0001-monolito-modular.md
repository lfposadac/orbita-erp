# 0001. Monolito modular en Go

**Estado:** aceptada

## Contexto

Órbita la desarrolla y opera una sola persona, y se vende a pymes que muchas veces la instalarán en un único servidor. Los módulos (CRM, ventas, inventario) comparten datos y necesitan transacciones que los crucen: convertir un pedido descuenta inventario en la misma operación.

## Decisión

Un solo binario Go con módulos en `internal/modules/*`, cada uno con su `Handler` y sus rutas, sobre una plataforma común en `internal/platform`. Las dependencias entre módulos son explícitas (funciones exportadas) y acíclicas.

Go por: binario estático pequeño (imagen distroless), concurrencia simple, tipado estricto, librería estándar sólida para HTTP y criptografía, y arranque inmediato.

## Alternativas

- **Microservicios:** transacciones distribuidas para algo que hoy es un `BEGIN … COMMIT`; más despliegues, observabilidad y costo sin un beneficio actual.
- **Monolito sin módulos:** más rápido al principio, pero los límites se borran y separar después es caro.
- **Node/NestJS:** viable, pero Go da mejor perfil de recursos para instalaciones pequeñas y encaja con la experiencia del autor.

## Consecuencias

- Un despliegue, una base de datos, transacciones ACID entre módulos.
- Si un módulo necesitara escalar aparte (por ejemplo, el asistente), ya tiene un límite claro para extraerlo.
- Todos los módulos comparten el mismo proceso: un error de memoria afecta a todo (mitigado por `Recoverer` y por la ausencia de estado global mutable).
