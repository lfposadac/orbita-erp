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
import type { AiChatRequest, AiChatResponse, AiStep, AuthResponse, LoginRequest, MfaChallenge, MfaLoginRequest, SignupRequest, TokenPair } from './types'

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
  /**
   * fetch con soporte de cuerpos en streaming, para las respuestas SSE. En la
   * app es el de `expo/fetch` (el global de React Native no entrega el cuerpo
   * por partes). Por omisión, el mismo fetch de las demás peticiones.
   */
  streamFetch?: typeof fetch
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

/** Lo que llega mientras el asistente responde en streaming. */
export interface ChatStreamHandlers {
  /** Fragmento de la respuesta. */
  onDelta?: (text: string) => void
  /** El modelo descartó el texto parcial (iba a usar herramientas). */
  onReset?: () => void
  /** Herramienta consultada. */
  onStep?: (step: AiStep) => void
}

/** Lee un cuerpo Server-Sent Events y entrega cada evento (nombre + JSON). */
export async function readSSE(res: Response, onEvent: (name: string, data: unknown) => void): Promise<void> {
  let buffer = ''
  const flush = (final: boolean) => {
    const frames = buffer.split(/\r?\n\r?\n/)
    buffer = final ? '' : (frames.pop() ?? '')
    for (const frame of frames) {
      let name = 'message'
      const data: string[] = []
      for (const line of frame.split(/\r?\n/)) {
        if (line.startsWith('event:')) name = line.slice(6).trim()
        else if (line.startsWith('data:')) data.push(line.slice(5).replace(/^ /, ''))
      }
      if (data.length) onEvent(name, JSON.parse(data.join('\n')))
    }
  }
  const reader = res.body?.getReader()
  if (!reader) {
    // Sin cuerpo en streaming: se procesa todo al final.
    buffer = await res.text()
    flush(true)
    return
  }
  const decoder = new TextDecoder()
  for (;;) {
    const { done, value } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })
    flush(false)
  }
  buffer += decoder.decode()
  flush(true)
}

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

  async function openStream(path: string, body: unknown, token: string | null, signal?: AbortSignal): Promise<Response> {
    const headers: Record<string, string> = { Accept: 'text/event-stream', 'Accept-Language': opts.language(), 'Content-Type': 'application/json' }
    if (token) headers.Authorization = `Bearer ${token}`
    let res: Response
    try {
      res = await (opts.streamFetch ?? doFetch)(`${base}/api${path}`, {
        method: 'POST',
        headers,
        body: JSON.stringify(body),
        credentials: opts.credentials,
        referrerPolicy: opts.referrerPolicy,
        signal,
      })
    } catch (err) {
      if (signal?.aborted) throw err
      throw new ApiError(0, opts.messages.offline())
    }
    if (!res.ok) {
      const e = (await res.json().catch(() => ({}))) as { error?: string; code?: string }
      throw new ApiError(res.status, e.error ?? opts.messages.httpError(res.status), e.code)
    }
    return res
  }

  /**
   * Pregunta al asistente con la respuesta en streaming (SSE). Resuelve con la
   * respuesta completa al llegar `done`; un evento `error` se lanza como ApiError.
   * Con `signal` se puede cancelar (el servidor deja de consultar al modelo).
   */
  async function chatStream(body: AiChatRequest, handlers: ChatStreamHandlers = {}, signal?: AbortSignal): Promise<AiChatResponse> {
    if (refreshToken && session.accessExpiring()) await session.refresh()
    const token = access
    let res: Response
    try {
      res = await openStream('/ai/chat/stream', body, token, signal)
    } catch (err) {
      if (!(err instanceof ApiError && err.status === 401 && token)) throw err
      if (!(await session.refresh())) {
        onLost?.()
        throw err
      }
      res = await openStream('/ai/chat/stream', body, access, signal)
    }
    let result: AiChatResponse | null = null
    let failure: ApiError | null = null
    await readSSE(res, (name, data) => {
      if (name === 'delta') handlers.onDelta?.((data as { text: string }).text)
      else if (name === 'reset') handlers.onReset?.()
      else if (name === 'step') handlers.onStep?.(data as AiStep)
      else if (name === 'done') result = data as AiChatResponse
      else if (name === 'error') failure = new ApiError(502, (data as { error: string }).error)
    })
    if (failure) throw failure
    if (!result) throw new ApiError(502, opts.messages.httpError(502))
    return result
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
    /**
     * Solo en la demo pública: avisa que se abrió la pantalla de inicio (conteo
     * anónimo por día, sin cookies). Nunca falla: fuera de la demo responde 404.
     */
    demoOpened: () => raw<void>('POST', '/demo/visit', undefined, null, 10_000).catch(() => undefined),
    /** Login y registro no llevan token. El login puede pedir el segundo factor. */
    login: (body: LoginRequest) => raw<AuthResponse | MfaChallenge>('POST', '/auth/login', body, null),
    signup: (body: SignupRequest) => raw<AuthResponse | MfaChallenge>('POST', '/auth/signup', body, null),
    /** Segundo paso del login: código TOTP o de recuperación. */
    mfa: (body: MfaLoginRequest) => raw<AuthResponse>('POST', '/auth/mfa', body, null),
    chatStream,
  }
}

export type ApiClient = ReturnType<typeof createApiClient>
