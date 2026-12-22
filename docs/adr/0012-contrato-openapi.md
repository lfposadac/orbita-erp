# 0012. Contrato OpenAPI y cliente compartido para la web y la app

**Estado:** aceptada. Reemplaza la copia de tipos de [0007](0007-app-movil-expo.md).

## Contexto

La web (`frontend/`) y la app (`mobile/`) tenían cada una su `lib/types.ts` y su `lib/api.ts` escritos a mano. Eran casi idénticos y se desincronizaban sin que nada lo detectara: un campo nuevo en Go podía llegar a un cliente y no al otro, y la lógica más delicada (una sola renovación del refresh token en vuelo) estaba implementada dos veces.

## Decisión

1. **`docs/openapi.yaml` (OpenAPI 3.1) es el contrato**, escrito a mano junto al código Go. `TestOpenAPIMatchesRoutes` recorre el router chi y falla si hay una ruta sin documentar, una documentada que ya no existe o un método distinto.
2. **Los tipos se generan** con `openapi-typescript` en `packages/api-client/src/schema.ts`. CI regenera y falla si el archivo commiteado no coincide (`npm run api:check`).
3. **`@orbita/api-client`** (npm workspaces) contiene los tipos y `createApiClient`: access token en memoria, renovación con una sola petición en vuelo, reintento tras un 401 y aviso de sesión perdida. Cada cliente solo aporta dónde guardar el refresh token (`TokenStorage`: sessionStorage en la web, Keychain/Keystore en el teléfono), la URL y los textos traducidos.
4. El paquete se publica como código TypeScript (sin compilar): Vite y Metro lo transpilan como el resto de la app.

## Alternativas

- **Generar la especificación desde Go** (anotaciones tipo swag o un framework con esquema): menos duplicación, pero acopla los handlers a una librería y llena el código de comentarios. Con 54 operaciones, mantener el YAML a mano y verificarlo contra el router es suficiente.
- **Validar también los cuerpos JSON contra el esquema** en las pruebas de integración: más cobertura; queda como mejora.
- **Cliente generado completo** (openapi-fetch u orval): tipa cada ruta, pero obliga a reescribir todas las pantallas y no resuelve la renovación de tokens, que es lo que más importa compartir.

## Consecuencias

- Un cambio en la API se hace en Go y en `docs/openapi.yaml`, se corre `make api-types` y TypeScript señala en la web y en la app lo que hay que ajustar.
- Un solo `package-lock.json` en la raíz; la web y la app usan la misma versión de React (la que fija Expo).
- La imagen Docker de la web se construye desde la raíz (`docker build -f frontend/Dockerfile .`).
- `lib/format.ts` sigue duplicado: depende de la plataforma (Intl en el navegador y en Hermes) y no es parte del contrato.
