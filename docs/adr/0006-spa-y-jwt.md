# 0006. SPA en React con JWT Bearer

**Estado:** aceptada, con mejora prevista

## Contexto

La aplicación es interactiva (pipeline con arrastrar y soltar, editor de documentos en vivo) y no necesita SEO: todo está detrás del inicio de sesión.

## Decisión

- SPA con React, TypeScript y Vite, servida por nginx en el mismo origen que la API (`/api`), de modo que no hace falta CORS en producción.
- Autenticación con JWT HS256 en la cabecera `Authorization`, de vida corta (12 h). El servidor relee rol y estado del usuario en cada petición.
- TanStack Query para el estado del servidor; sin librería de componentes para mantener el bundle pequeño y el diseño propio.

## Alternativas

- **Next.js / SSR:** sin beneficio de SEO aquí y con más piezas que operar.
- **Sesiones con cookie desde el inicio:** más seguro frente a XSS, pero requiere protección CSRF. Se dejó como mejora para no bloquear la primera versión.

## Consecuencias

- El token vive en `localStorage`; un XSS podría robarlo. Mitigaciones actuales: CSP estricta sin scripts de terceros, ningún HTML de usuario renderizado, vida corta del token y desactivación inmediata de usuarios.
- Mejora prevista: cookie `HttpOnly; Secure; SameSite=Strict` con token CSRF y refresh tokens revocables ([security.md](../security.md)).
