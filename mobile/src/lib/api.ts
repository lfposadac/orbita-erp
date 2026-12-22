// Cliente de la API para la app: @orbita/api-client con el refresh token en el
// llavero del sistema (lib/storage.ts). Mismo patrón que la web: access token
// corto en memoria, renovación automática (una sola a la vez) y errores en el
// idioma de la interfaz.
import { createApiClient } from '@orbita/api-client'
import { fetch as expoFetch } from 'expo/fetch'
import { getLang, t } from '@/i18n'
import { tokenStore } from './storage'

export { ApiError, qs } from '@orbita/api-client'
export type { AuthResponse, MfaChallenge } from '@orbita/api-client'

// URL de la API Go. Se fija al compilar con EXPO_PUBLIC_API_URL.
export const API_URL = (process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:8080').replace(/\/$/, '')

/** Sitio web de Órbita: documentos legales y ajustes avanzados. */
export const WEB_URL = (process.env.EXPO_PUBLIC_WEB_URL ?? 'https://lfposadac.github.io/orbita-erp').replace(/\/$/, '')

export const api = createApiClient({
  baseUrl: API_URL,
  storage: tokenStore,
  language: getLang,
  messages: {
    offline: () => t('No hay conexión con el servidor. Si es la primera visita del día, puede estar despertando: intenta de nuevo en un minuto.'),
    httpError: (status) => t('Error {status}', { status }),
  },
  timeoutMs: 90_000,
  // El fetch global de React Native no entrega el cuerpo por partes; el de
  // expo/fetch sí: lo necesita la respuesta en streaming del asistente.
  streamFetch: expoFetch as unknown as typeof fetch,
})
