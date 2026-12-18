/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** URL de la API. Vacía = mismo origen (detrás de nginx). */
  readonly VITE_API_URL?: string
  /** "true" en la demo pública: credenciales precargadas y aviso de servidor dormido. */
  readonly VITE_DEMO?: string
  /** "true" permite mostrar la app dentro de un iframe (simuladores, portafolio). Por defecto se bloquea. */
  readonly VITE_ALLOW_EMBED?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
