/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** URL de la API. Vacía = mismo origen (detrás de nginx). */
  readonly VITE_API_URL?: string
  /** "true" en la demo pública: credenciales precargadas y aviso de servidor dormido. */
  readonly VITE_DEMO?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
