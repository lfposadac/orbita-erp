// Almacén de tokens del cliente (patrón access token + refresh token).
//
// - Access token: SOLO en memoria (variable de módulo). Un XSS no lo encuentra
//   en ningún almacenamiento y muere al cerrar o recargar la pestaña.
// - Refresh token: en sessionStorage, para sobrevivir a una recarga. Es de un
//   solo uso (rota en cada renovación) y el servidor revoca toda la sesión si
//   alguien reutiliza uno viejo, así que copiarlo tiene poco valor.
// - Nada va en localStorage ni en cookies (no hay CSRF que defender).
//
// Responsabilidad única: guardar y leer tokens. Renovarlos es cosa de api.ts.

const REFRESH_KEY = 'orbita.refresh'

let access: string | null = null
let accessExp = 0 // ms epoch

export interface TokenPair {
  access_token: string
  expires_at: string
  refresh_token: string
  refresh_expires_at: string
}

function storage(): Storage | null {
  try {
    return window.sessionStorage
  } catch {
    return null // modo privado estricto: la sesión vive solo en memoria
  }
}

let memRefresh: string | null = null

export const tokens = {
  access: () => access,
  /** ¿El access token vence en menos de `marginMs`? */
  accessExpiring: (marginMs = 30_000) => !access || Date.now() > accessExp - marginMs,
  accessExpiresAt: () => (access ? accessExp : null),
  refresh: () => storage()?.getItem(REFRESH_KEY) ?? memRefresh,
  save(p: TokenPair) {
    access = p.access_token
    accessExp = Date.parse(p.expires_at) || Date.now() + 10 * 60_000
    memRefresh = p.refresh_token
    storage()?.setItem(REFRESH_KEY, p.refresh_token)
  },
  clear() {
    access = null
    accessExp = 0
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
