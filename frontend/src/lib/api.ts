// Cliente HTTP mínimo sobre fetch. Adjunta el access token, lo renueva solo
// con el refresh token antes de que venza (o tras un 401) y normaliza errores.
//
// Seguridad:
// - Tokens: ver lib/tokens.ts (access en memoria, refresh rotativo).
// - credentials: 'omit' — la API autentica con Bearer, no con cookies, así que
//   no hay superficie de CSRF ni cookies de terceros.
// - Los mensajes de error que se muestran vienen del servidor, que nunca
//   incluye detalles internos (httpx.Fail).
import { getLang, t } from '../i18n'
import { tokens, type TokenPair } from './tokens'
import type { Me } from './types'

/** URL de la API. Vacía = mismo origen (nginx). En GitHub Pages apunta a Render. */
export const API_URL = (import.meta.env.VITE_API_URL ?? '').replace(/\/$/, '')
export const IS_REMOTE_DEMO = import.meta.env.VITE_DEMO === 'true'

export type AuthResponse = TokenPair & { user: Me }

export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

let onUnauthorized: (() => void) | null = null
export const onSessionLost = (fn: () => void) => {
  onUnauthorized = fn
}

// Una sola renovación en vuelo: si diez peticiones encuentran el token por
// vencer, todas esperan la misma. Rotar dos veces el mismo refresh token se
// interpretaría como robo y cerraría la sesión.
let refreshing: Promise<boolean> | null = null

export function refreshSession(): Promise<boolean> {
  const rt = tokens.refresh()
  if (!rt) return Promise.resolve(false)
  refreshing ??= raw<AuthResponse>('POST', '/auth/refresh', { refresh_token: rt }, null)
    .then((r) => {
      tokens.save(r)
      return true
    })
    .catch(() => false)
    .finally(() => {
      refreshing = null
    })
  return refreshing
}

/** Cierra la sesión en el servidor (revoca el refresh token) y borra los tokens locales. */
export async function endSession() {
  const rt = tokens.refresh()
  tokens.clear()
  if (rt) await raw('POST', '/auth/logout', { refresh_token: rt }, null).catch(() => undefined)
}

async function raw<T>(method: string, path: string, body: unknown, token: string | null, timeoutMs = 60_000): Promise<T> {
  // Accept-Language: la API responde los errores en el idioma de la interfaz.
  const headers: Record<string, string> = { Accept: 'application/json', 'Accept-Language': getLang() }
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
    throw new ApiError(0, IS_REMOTE_DEMO ? t('El servidor no respondió. Si es la primera visita en un rato puede estar despertando: intenta de nuevo en un minuto.') : t('No hay conexión con el servidor.'))
  } finally {
    clearTimeout(timer)
  }
  if (res.status === 204) return undefined as T
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new ApiError(res.status, (data as { error?: string }).error ?? t('Error {status}', { status: res.status }))
  return data as T
}

async function request<T>(method: string, path: string, body?: unknown, timeoutMs?: number): Promise<T> {
  if (tokens.refresh() && tokens.accessExpiring()) await refreshSession()
  const token = tokens.access()
  try {
    return await raw<T>(method, path, body, token, timeoutMs)
  } catch (err) {
    // 401 con sesión: quizá el access token se invalidó antes de tiempo
    // (reinicio del servidor, reloj desfasado). Un intento de renovación.
    if (err instanceof ApiError && err.status === 401 && token) {
      if (await refreshSession()) return raw<T>(method, path, body, tokens.access(), timeoutMs)
      onUnauthorized?.()
    }
    throw err
  }
}

export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body ?? {}),
  put: <T>(path: string, body: unknown) => request<T>('PUT', path, body),
  patch: <T>(path: string, body: unknown) => request<T>('PATCH', path, body),
  del: (path: string) => request<void>('DELETE', path),
  /** El plan gratuito de Render tarda ~1 min en despertar: este ping espera hasta 2 min. */
  wake: () => raw<{ status: string }>('GET', '/health', undefined, null, 120_000),
  /** Login y registro no llevan token. */
  auth: (path: '/auth/login' | '/auth/signup', body: unknown) => raw<AuthResponse>('POST', path, body, null),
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
