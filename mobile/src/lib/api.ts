// Cliente HTTP de la app. Mismo patrón que la web: access token corto en
// memoria, refresh token rotativo en almacenamiento seguro, renovación
// automática (una sola a la vez) y errores en el idioma de la interfaz.
import { getLang, t } from '@/i18n'
import { tokenStore } from './storage'
import type { Me } from './types'

// URL de la API Go. Se fija al compilar con EXPO_PUBLIC_API_URL.
export const API_URL = (process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:8080').replace(/\/$/, '')

export class ApiError extends Error {
  status: number
  code?: string
  constructor(status: number, message: string, code?: string) {
    super(message)
    this.status = status
    this.code = code
  }
}

/** Respuesta del login cuando la cuenta tiene verificación en dos pasos. */
export interface MfaChallenge {
  mfa_required: true
  mfa_token: string
}

/** Sitio web de Órbita: documentos legales y ajustes avanzados. */
export const WEB_URL = (process.env.EXPO_PUBLIC_WEB_URL ?? 'https://lfposadac.github.io/orbita-erp').replace(/\/$/, '')

export interface AuthResponse {
  access_token: string
  expires_at: string
  refresh_token: string
  refresh_expires_at: string
  user: Me
}

let access: string | null = null
let accessExp = 0
let refreshToken: string | null = null
let onUnauthorized: (() => void) | null = null
let refreshing: Promise<boolean> | null = null

export const session = {
  /** Carga el refresh token guardado (al abrir la app). */
  async load() {
    refreshToken = await tokenStore.get()
    return refreshToken
  },
  async save(r: AuthResponse) {
    access = r.access_token
    accessExp = Date.parse(r.expires_at) || Date.now() + 10 * 60_000
    refreshToken = r.refresh_token
    await tokenStore.set(r.refresh_token)
  },
  async clear() {
    access = null
    accessExp = 0
    refreshToken = null
    await tokenStore.clear()
  },
  onUnauthorized(fn: () => void) {
    onUnauthorized = fn
  },
}

/** Cambia el refresh token por un par nuevo. Nunca rota dos veces en paralelo. */
export function refreshSession(): Promise<boolean> {
  if (!refreshToken) return Promise.resolve(false)
  const rt = refreshToken
  refreshing ??= raw<AuthResponse>('POST', '/auth/refresh', { refresh_token: rt }, null)
    .then(async (r) => {
      await session.save(r)
      return true
    })
    .catch(() => false)
    .finally(() => {
      refreshing = null
    })
  return refreshing
}

/** Revoca la sesión en el servidor y borra los tokens locales. */
export async function endSession() {
  const rt = refreshToken
  await session.clear()
  if (rt) await raw('POST', '/auth/logout', { refresh_token: rt }, null).catch(() => undefined)
}

async function raw<T>(method: string, path: string, body: unknown, token: string | null, timeoutMs = 90_000): Promise<T> {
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
      signal: ctrl.signal,
    })
  } catch {
    throw new ApiError(0, t('No hay conexión con el servidor. Si es la primera visita del día, puede estar despertando: intenta de nuevo en un minuto.'))
  } finally {
    clearTimeout(timer)
  }
  if (res.status === 204) return undefined as T
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    const e = data as { error?: string; code?: string }
    throw new ApiError(res.status, e.error ?? t('Error {status}', { status: res.status }), e.code)
  }
  return data as T
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  if (refreshToken && (!access || Date.now() > accessExp - 30_000)) await refreshSession()
  const token = access
  try {
    return await raw<T>(method, path, body, token)
  } catch (err) {
    if (err instanceof ApiError && err.status === 401 && token) {
      if (await refreshSession()) return raw<T>(method, path, body, access)
      onUnauthorized?.()
    }
    throw err
  }
}

export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body ?? {}),
  patch: <T>(path: string, body: unknown) => request<T>('PATCH', path, body),
  login: (email: string, password: string) => raw<AuthResponse | MfaChallenge>('POST', '/auth/login', { email, password }, null),
  mfa: (body: { mfa_token: string; code?: string; recovery_code?: string }) => raw<AuthResponse>('POST', '/auth/mfa', body, null),
  /** El plan gratis de Render tarda ~1 min en despertar: este ping espera hasta 2 min. */
  wake: () => raw<{ status: string }>('GET', '/health', undefined, null, 120_000),
}

export function qs(params: Record<string, string | number | undefined | null>): string {
  const p = Object.entries(params).filter(([, v]) => v !== undefined && v !== null && v !== '')
  return p.length ? '?' + p.map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(String(v))}`).join('&') : ''
}
