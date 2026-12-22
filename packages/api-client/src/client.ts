// Cliente HTTP de la API de Órbita, el mismo para la web y para la app.
//
// Patrón access token + refresh token:
// - El access token (JWT de minutos) vive SOLO en memoria de este módulo.
// - El refresh token rota en cada renovación; dónde se guarda lo decide cada
//   cliente con un TokenStorage (sessionStorage en la web, Keychain/Keystore en
//   el teléfono).
// - Una sola renovación en vuelo: si diez peticiones encuentran el token por
//   vencer, todas esperan el mismo POST /auth/refresh. Rotar dos veces el mismo
//   refresh token se interpreta como robo y el servidor revoca la sesión.
// - Un 401 con sesión provoca un intento de renovación y un reintento; si la
//   renovación falla, se avisa con onSessionLost.
//
// No usa cookies (Bearer, sin CSRF) ni guarda nada por su cuenta.
import type { AuthResponse, LoginRequest, MfaChallenge, MfaLoginRequest, SignupRequest, TokenPair } from './types'

/** Dónde persiste el refresh token. Puede ser síncrono (web) o asíncrono (SecureStore). */
export interface TokenStorage {
  load(): string | null | Promise<string | null>
  save(refreshToken: string): void | Promise<void>
  clear(): void | Promise<void>
}

export interface ClientOptions {
  /** Origen de la API sin `/api` ni barra final. Vacío = mismo origen. */
  baseUrl: string
  storage: TokenStorage
  /** Idioma de la interfaz: la API responde los errores en ese idioma. */
  language: () => string
  /** Textos de error que no vienen del servidor, ya traducidos. */
  messages: {
    offline: () => string
    httpError: (status: number) => string
  }
  /** Tiempo máximo por petición. Por omisión, 60 s. */
  timeoutMs?: number
  /** Margen antes del vencimiento del access token para renovarlo. Por omisión, 30 s. */
  refreshMarginMs?: number
  credentials?: RequestCredentials
  referrerPolicy?: ReferrerPolicy
  /** Para pruebas. */
  fetch?: typeof fetch
  now?: () => number
}

export class ApiError extends Error {
  readonly status: number
  /** Código estable para la interfaz (p. ej. mfa_setup_required). */
  readonly code?: string
  constructor(status: number, message: string, code?: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

export type Method = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'

/** Construye un query string omitiendo valores vacíos (y `false`). */
export function qs(params: Record<string, string | number | boolean | undefined | null>): string {
  const p = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== null && v !== '' && v !== false) p.set(k, String(v))
  }
  const s = p.toString()
  return s ? `?${s}` : ''
}

// Vida por omisión si la API no informa el vencimiento (no debería pasar).
const FALLBACK_ACCESS_TTL = 10 * 60_000

export function createApiClient(opts: ClientOptions) {
  const doFetch = opts.fetch ?? ((...args: Parameters<typeof fetch>) => globalThis.fetch(...args))
  const now = opts.now ?? Date.now
  const base = opts.baseUrl.replace(/\/$/, '')
  const margin = opts.refreshMarginMs ?? 30_000

  let access: string | null = null
  let accessExp = 0
  let refreshToken: string | null = null
  let refreshing: Promise<boolean> | null = null
  let onLost: (() => void) | null = null

  // Si el almacenamiento es síncrono, la sesión se conoce desde el arranque
  // (la web decide sin parpadeo si mostrar el login).
  // Con almacenamiento asíncrono la app llama a session.load() al abrir.
  const initial = opts.storage.load()
  if (typeof initial === 'string' || initial === null) refreshToken = initial
  else initial.catch(() => undefined)

  async function raw<T>(method: Method, path: string, body: unknown, token: string | null, timeoutMs = opts.timeoutMs ?? 60_000): Promise<T> {
    const headers: Record<string, string> = { Accept: 'application/json', 'Accept-Language': opts.language() }
    if (token) headers.Authorization = `Bearer ${token}`
    if (body !== undefined) headers['Content-Type'] = 'application/json'

    const ctrl = new AbortController()
    const timer = setTimeout(() => ctrl.abort(), timeoutMs)
    let res: Response
    try {
      res = await doFetch(`${base}/api${path}`, {
        method,
        headers,
        body: body === undefined ? undefined : JSON.stringify(body),
        credentials: opts.credentials,
        referrerPolicy: opts.referrerPolicy,
        signal: ctrl.signal,
      })
    } catch {
      throw new ApiError(0, opts.messages.offline())
    } finally {
      clearTimeout(timer)
    }
    if (res.status === 204) return undefined as T
    const data: unknown = await res.json().catch(() => ({}))
    if (!res.ok) {
      const e = data as { error?: string; code?: string }
      throw new ApiError(res.status, e.error ?? opts.messages.httpError(res.status), e.code)
    }
    return data as T
  }

  const session = {
    /** Lee el refresh token guardado. En la app (almacenamiento asíncrono) se llama al abrir. */
    async load(): Promise<string | null> {
      refreshToken = await opts.storage.load()
      return refreshToken
    },
    async save(p: TokenPair): Promise<void> {
      access = p.access_token
      accessExp = Date.parse(p.expires_at) || now() + FALLBACK_ACCESS_TTL
      refreshToken = p.refresh_token
      await opts.storage.save(p.refresh_token)
    },
    async clear(): Promise<void> {
      access = null
      accessExp = 0
      refreshToken = null
      await opts.storage.clear()
    },
    /** ¿Hay una sesión que se pueda renovar? */
    active: () => refreshToken !== null,
    accessToken: () => access,
    accessExpiresAt: () => (access ? accessExp : null),
    accessExpiring: (marginMs = margin) => !access || now() > accessExp - marginMs,
    /** Se llama cuando la sesión se pierde (renovación rechazada tras un 401). */
    onLost(fn: (() => void) | null) {
      onLost = fn
    },
    /** Cambia el refresh token por un par nuevo. Nunca rota dos veces en paralelo. */
    refresh(): Promise<boolean> {
      const rt = refreshToken
      if (!rt) return Promise.resolve(false)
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
    },
    /** Revoca la sesión en el servidor y borra los tokens locales. */
    async end(): Promise<void> {
      const rt = refreshToken
      await session.clear()
      if (rt) await raw('POST', '/auth/logout', { refresh_token: rt }, null).catch(() => undefined)
    },
  }

  async function request<T>(method: Method, path: string, body?: unknown, timeoutMs?: number): Promise<T> {
    if (refreshToken && session.accessExpiring()) await session.refresh()
    const token = access
    try {
      return await raw<T>(method, path, body, token, timeoutMs)
    } catch (err) {
      // 401 con sesión: quizá el access token se invalidó antes de tiempo
      // (reinicio del servidor, reloj desfasado). Un intento de renovación.
      if (err instanceof ApiError && err.status === 401 && token) {
        if (await session.refresh()) return raw<T>(method, path, body, access, timeoutMs)
        onLost?.()
      }
      throw err
    }
  }

  return {
    session,
    request,
    get: <T>(path: string) => request<T>('GET', path),
    post: <T>(path: string, body?: unknown) => request<T>('POST', path, body ?? {}),
    put: <T>(path: string, body: unknown) => request<T>('PUT', path, body),
    patch: <T>(path: string, body: unknown) => request<T>('PATCH', path, body),
    del: (path: string, body?: unknown) => request<void>('DELETE', path, body),
    /** El plan gratuito de Render tarda ~1 min en despertar: este ping espera hasta 2 min. */
    wake: () => raw<{ status: string }>('GET', '/health', undefined, null, 120_000),
    /** Login y registro no llevan token. El login puede pedir el segundo factor. */
    login: (body: LoginRequest) => raw<AuthResponse | MfaChallenge>('POST', '/auth/login', body, null),
    signup: (body: SignupRequest) => raw<AuthResponse | MfaChallenge>('POST', '/auth/signup', body, null),
    /** Segundo paso del login: código TOTP o de recuperación. */
    mfa: (body: MfaLoginRequest) => raw<AuthResponse>('POST', '/auth/mfa', body, null),
  }
}

export type ApiClient = ReturnType<typeof createApiClient>
