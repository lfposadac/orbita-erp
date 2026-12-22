// Dónde guarda la web el refresh token (patrón access token + refresh token).
//
// - Access token: SOLO en memoria, dentro de @orbita/api-client. Un XSS no lo
//   encuentra en ningún almacenamiento y muere al cerrar o recargar la pestaña.
// - Refresh token: en sessionStorage, para sobrevivir a una recarga. Es de un
//   solo uso (rota en cada renovación) y el servidor revoca toda la sesión si
//   alguien reutiliza uno viejo, así que copiarlo tiene poco valor.
// - Nada va en localStorage ni en cookies (no hay CSRF que defender).
//
// Responsabilidad única: persistir el refresh token. Renovarlo es cosa del cliente.
import type { TokenStorage } from '@orbita/api-client'

const REFRESH_KEY = 'orbita.refresh'

function storage(): Storage | null {
  try {
    return window.sessionStorage
  } catch {
    return null // modo privado estricto: la sesión vive solo en memoria
  }
}

let memRefresh: string | null = null

export const webTokenStorage: TokenStorage = {
  load: () => storage()?.getItem(REFRESH_KEY) ?? memRefresh,
  save(token) {
    memRefresh = token
    storage()?.setItem(REFRESH_KEY, token)
  },
  clear() {
    memRefresh = null
    const s = storage()
    s?.removeItem(REFRESH_KEY)
    // Limpia formatos de versiones anteriores (JWT de larga vida guardado).
    s?.removeItem('orbita.session')
    try {
      localStorage.removeItem('orbita.token')
    } catch {
      /* sin almacenamiento */
    }
  },
}
