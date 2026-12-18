// Cliente HTTP mínimo sobre fetch. Adjunta el token, normaliza errores y
// cierra la sesión si el backend responde 401.
//
// Seguridad:
// - El token vive en sessionStorage, no en localStorage: muere al cerrar la
//   pestaña y no queda en disco indefinidamente (ver docs/frontend.md#seguridad).
// - credentials: 'omit' — la API autentica con Bearer, no con cookies, así que
//   no hay superficie de CSRF ni cookies de terceros.
// - Los mensajes de error que se muestran vienen del servidor, que nunca
//   incluye detalles internos (httpx.Fail).

const TOKEN_KEY = 'orbita.session'

/** URL de la API. Vacía = mismo origen (nginx). En GitHub Pages apunta a Render. */
export const API_URL = (import.meta.env.VITE_API_URL ?? '').replace(/\/$/, '')
export const IS_REMOTE_DEMO = import.meta.env.VITE_DEMO === 'true'

export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

let onUnauthorized: (() => void) | null = null

export const session = {
  get: () => {
    try {
      return sessionStorage.getItem(TOKEN_KEY)
    } catch {
      return null
    }
  },
  set: (t: string) => {
    try {
      sessionStorage.setItem(TOKEN_KEY, t)
    } catch {
      /* modo privado sin almacenamiento: la sesión vive solo en memoria */
    }
  },
  clear: () => {
    try {
      sessionStorage.removeItem(TOKEN_KEY)
      localStorage.removeItem('orbita.token') // limpia el formato anterior
    } catch {
      /* sin almacenamiento */
    }
  },
  onUnauthorized: (fn: () => void) => {
    onUnauthorized = fn
  },
}

/**
 * Vencimiento del JWT en milisegundos. Solo se usa para la experiencia (cerrar la
 * sesión a tiempo): la validez real la decide el servidor, que verifica la firma.
 */
export function tokenExpiry(token: string): number | null {
  try {
    const payload = token.split('.')[1]
    if (!payload) return null
    const json = JSON.parse(atob(payload.replace(/-/g, '+').replace(/_/g, '/'))) as { exp?: number }
    return typeof json.exp === 'number' ? json.exp * 1000 : null
  } catch {
    return null
  }
}

async function request<T>(method: string, path: string, body?: unknown, timeoutMs = 60_000): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json' }
  const token = session.get()
  if (token) headers.Authorization = `Bearer ${token}`
  if (body !== undefined) headers['Content-Type'] = 'application/json'

  const ctrl = new AbortController()
  const timer = setTimeout(() => ctrl.abort(), timeoutMs)
  let res: Response
  try {
    res = await fetch(`${API_URL}/api${path}`, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
      credentials: 'omit',
      referrerPolicy: 'no-referrer',
      signal: ctrl.signal,
    })
  } catch {
    throw new ApiError(0, IS_REMOTE_DEMO ? 'El servidor no respondió. Si es la primera visita en un rato puede estar despertando: intenta de nuevo en un minuto.' : 'No hay conexión con el servidor.')
  } finally {
    clearTimeout(timer)
  }
  if (res.status === 204) return undefined as T
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    if (res.status === 401 && token) onUnauthorized?.()
    throw new ApiError(res.status, (data as { error?: string }).error ?? `Error ${res.status}`)
  }
  return data as T
}

export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body ?? {}),
  put: <T>(path: string, body: unknown) => request<T>('PUT', path, body),
  patch: <T>(path: string, body: unknown) => request<T>('PATCH', path, body),
  del: (path: string) => request<void>('DELETE', path),
  /** El plan gratuito de Render tarda ~1 min en despertar: este ping espera hasta 2 min. */
  wake: () => request<{ status: string }>('GET', '/health', undefined, 120_000),
}

/** Construye un query string omitiendo valores vacíos. */
export function qs(params: Record<string, string | number | boolean | undefined | null>): string {
  const p = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== null && v !== '' && v !== false) p.set(k, String(v))
  }
  const s = p.toString()
  return s ? `?${s}` : ''
}
