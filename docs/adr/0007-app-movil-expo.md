# 0007. App móvil con React Native y Expo

**Estado:** aceptada. La copia de tipos y del cliente HTTP la reemplaza [0012](0012-contrato-openapi.md).

## Contexto

Los vendedores trabajan en la calle: consultan la cartera de un cliente antes de visitarlo, mueven negocios en el pipeline y confirman pedidos desde el teléfono. Además, el proyecto necesita una demo pública que se abra con un enlace.

## Decisión

Una app en React Native con **Expo SDK 58** y **Expo Router** (`mobile/`), que consume la misma API Go que el cliente web. La sesión se guarda en el llavero del sistema con `expo-secure-store` en iOS/Android y en `localStorage` en web. La misma base de código se exporta a web (`expo export -p web`) y se publica en GitHub Pages como demo.

Tipos y formato se copian del frontend web (`lib/types.ts`, `lib/format.ts`) en lugar de un paquete compartido, para no meter un monorepo con workspaces por dos archivos.

## Alternativas

- **PWA del frontend web:** sin trabajo extra, pero sin llavero del sistema, sin experiencia nativa y sin publicación en tiendas.
- **Flutter o nativo:** otro lenguaje y otra base de código; React Native reutiliza TypeScript, TanStack Query y los tipos.
- **Paquete compartido de tipos (workspaces):** más correcto a largo plazo; se hará cuando haya más código común que dos archivos.

## Consecuencias

- Un mismo equipo de TypeScript mantiene web y móvil.
- La duplicación de `types.ts` y `format.ts` debe mantenerse sincronizada (lo revisa `orbita-pre-merge`).
- Expo cambia entre SDKs: `mobile/AGENTS.md` (de la plantilla oficial) obliga a consultar la documentación de la versión instalada.
