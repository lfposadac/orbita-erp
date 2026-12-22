// Cliente de la API para la web: @orbita/api-client configurado para el
// navegador. La lógica de tokens y renovación vive en el paquete compartido.
//
// Seguridad:
// - Tokens: ver lib/tokens.ts (access en memoria, refresh rotativo).
// - credentials: 'omit' — la API autentica con Bearer, no con cookies, así que
//   no hay superficie de CSRF ni cookies de terceros.
// - Los mensajes de error que se muestran vienen del servidor, que nunca
//   incluye detalles internos (httpx.Fail).
import { createApiClient } from '@orbita/api-client'
import { getLang, t } from '../i18n'
import { webTokenStorage } from './tokens'

export { ApiError, qs } from '@orbita/api-client'
export type { AuthResponse, MfaChallenge } from '@orbita/api-client'

/** URL de la API. Vacía = mismo origen (nginx). En GitHub Pages apunta a Render. */
export const API_URL = (import.meta.env.VITE_API_URL ?? '').replace(/\/$/, '')
export const IS_REMOTE_DEMO = import.meta.env.VITE_DEMO === 'true'

export const api = createApiClient({
  baseUrl: API_URL,
  storage: webTokenStorage,
  language: getLang,
  messages: {
    offline: () =>
      IS_REMOTE_DEMO
        ? t('El servidor no respondió. Si es la primera visita en un rato puede estar despertando: intenta de nuevo en un minuto.')
        : t('No hay conexión con el servidor.'),
    httpError: (status) => t('Error {status}', { status }),
  },
  credentials: 'omit',
  referrerPolicy: 'no-referrer',
})

/** Descarga un JSON de la API como archivo (exportaciones de datos). */
export async function downloadJSON(path: string, filename: string) {
  const data = await api.get<unknown>(path)
  const url = URL.createObjectURL(new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' }))
  const a = Object.assign(document.createElement('a'), { href: url, download: filename })
  document.body.append(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
