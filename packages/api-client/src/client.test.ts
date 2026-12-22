import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError, createApiClient, qs, type TokenStorage } from './client'
import type { AuthResponse, Me } from './types'

// Servidor falso: responde como la API Go lo suficiente para ejercitar la
// renovación de tokens. Cada refresh token sirve una sola vez, como en el
// servidor real (reutilizarlo revoca la sesión).

const me: Me = {
  id: 'u1',
  name: 'Demo',
  email: 'demo@orbita.dev',
  role: 'owner',
  tenant_id: 't1',
  company: 'Andina',
  currency: 'COP',
  tax_rate: 19,
  mfa_enabled: false,
  require_mfa_admins: false,
  mfa_setup_required: false,
  pending_consents: [],
}

interface Call {
  method: string
  path: string
  auth: string | null
  lang: string | null
  body: unknown
}

function fakeServer(clock: { now: number }) {
  let n = 0
  const validAccess = new Set<string>()
  const validRefresh = new Set<string>()
  const calls: Call[] = []
  let refreshDelayMs = 0
  let refreshFails = false
  let down = false
  let streamBody: string | null = ''

  function issue(): AuthResponse {
    n++
    const pair = {
      access_token: `a${n}`,
      expires_at: new Date(clock.now + 15 * 60_000).toISOString(),
      refresh_token: `r${n}`,
      refresh_expires_at: new Date(clock.now + 24 * 3600_000).toISOString(),
      user: me,
    }
    validAccess.add(pair.access_token)
    validRefresh.add(pair.refresh_token)
    return pair
  }

  const json = (status: number, body: unknown) =>
    new Response(status === 204 ? null : JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

  const fetch = vi.fn(async (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    if (down) throw new TypeError('Failed to fetch')
    const url = new URL(String(input), 'http://api.test')
    const headers = new Headers(init?.headers)
    const body = init?.body ? JSON.parse(String(init.body)) : undefined
    const path = url.pathname.replace(/^\/api/, '') + url.search
    calls.push({ method: init?.method ?? 'GET', path, auth: headers.get('Authorization'), lang: headers.get('Accept-Language'), body })

    if (path === '/auth/refresh') {
      if (refreshDelayMs) await new Promise((r) => setTimeout(r, refreshDelayMs))
      const rt = (body as { refresh_token: string }).refresh_token
      if (refreshFails || !validRefresh.delete(rt)) return json(401, { error: 'sesión inválida' })
      return json(200, issue())
    }
    if (path === '/auth/logout') return json(204, null)
    if (path === '/auth/login') return json(200, issue())
    if (path === '/boom') return json(500, {})
    if (path === '/conflict') return json(409, { error: 'el documento ya está facturado', code: 'already_invoiced' })
    if (path === '/ai/chat/stream') {
      const token = headers.get('Authorization')?.replace('Bearer ', '') ?? ''
      if (!validAccess.has(token)) return json(401, { error: 'no autenticado' })
      if (streamBody === null) return json(503, { error: 'el asistente está ocupado' })
      // Fragmentos cortados en lugares arbitrarios, incluso a mitad de un evento.
      const bytes = new TextEncoder().encode(streamBody)
      const cuts = [0, 7, 30, 31, 64, 100, bytes.length].filter((n, i, a) => n <= bytes.length && a.indexOf(n) === i)
      return new Response(
        new ReadableStream({
          start(c) {
            for (let i = 1; i < cuts.length; i++) c.enqueue(bytes.slice(cuts[i - 1], cuts[i]))
            c.close()
          },
        }),
        { status: 200, headers: { 'Content-Type': 'text/event-stream' } },
      )
    }

    const token = headers.get('Authorization')?.replace('Bearer ', '') ?? ''
    if (!validAccess.has(token)) return json(401, { error: 'no autenticado' })
    return json(200, { ok: true, path })
  })

  return {
    fetch,
    calls,
    issue,
    refreshCalls: () => calls.filter((c) => c.path === '/auth/refresh').length,
    /** El servidor olvida los access tokens (p. ej. se reinició con otra clave). */
    revokeAccess: () => validAccess.clear(),
    set refreshDelayMs(ms: number) {
      refreshDelayMs = ms
    },
    set refreshFails(v: boolean) {
      refreshFails = v
    },
    set down(v: boolean) {
      down = v
    },
    set streamBody(v: string | null) {
      streamBody = v
    },
  }
}

function memoryStorage(initial: string | null = null): TokenStorage & { value: string | null } {
  return {
    value: initial,
    load() {
      return this.value
    },
    save(v) {
      this.value = v
    },
    clear() {
      this.value = null
    },
  }
}

function setup(opts: { refreshToken?: string | null; lang?: string } = {}) {
  const clock = { now: Date.parse('2026-12-22T15:00:00Z') }
  const server = fakeServer(clock)
  const storage = memoryStorage(opts.refreshToken ?? null)
  const client = createApiClient({
    baseUrl: 'http://api.test/',
    storage,
    language: () => opts.lang ?? 'es',
    messages: { offline: () => 'sin conexión', httpError: (s) => `Error ${s}` },
    fetch: server.fetch,
    now: () => clock.now,
  })
  return { client, server, storage, clock }
}

describe('renovación del access token', () => {
  let env: ReturnType<typeof setup>

  beforeEach(async () => {
    env = setup()
    await env.client.session.save(env.server.issue())
  })

  it('10 peticiones simultáneas con el token por vencer hacen UN solo POST /auth/refresh', async () => {
    env.clock.now += 14 * 60_000 + 45_000 // quedan 15 s: dentro del margen de 30 s
    env.server.refreshDelayMs = 20 // la renovación tarda: todas llegan mientras está en vuelo

    const results = await Promise.all(Array.from({ length: 10 }, (_, i) => env.client.get<{ ok: boolean }>(`/contacts?page=${i}`)))

    expect(results.every((r) => r.ok)).toBe(true)
    expect(env.server.refreshCalls()).toBe(1)
    const data = env.server.calls.filter((c) => c.path.startsWith('/contacts'))
    expect(data).toHaveLength(10)
    // Todas salieron con el access token nuevo, no con el que vencía.
    expect(new Set(data.map((c) => c.auth))).toEqual(new Set(['Bearer a2']))
    expect(env.storage.value).toBe('r2')
  })

  it('no renueva si el token aún tiene vida', async () => {
    await env.client.get('/me')
    expect(env.server.refreshCalls()).toBe(0)
  })

  it('tras un 401 renueva una vez y reintenta la petición', async () => {
    env.server.revokeAccess()

    const r = await env.client.get<{ path: string }>('/deals')

    expect(r.path).toBe('/deals')
    expect(env.server.refreshCalls()).toBe(1)
    expect(env.server.calls.map((c) => `${c.path} ${c.auth ?? ''}`)).toEqual(['/deals Bearer a1', '/auth/refresh ', '/deals Bearer a2'])
  })

  it('si la renovación falla, avisa que la sesión se perdió y propaga el 401', async () => {
    const lost = vi.fn()
    env.client.session.onLost(lost)
    env.server.revokeAccess()
    env.server.refreshFails = true

    const err = await env.client.get('/deals').catch((e: unknown) => e)

    expect(err).toBeInstanceOf(ApiError)
    expect((err as ApiError).status).toBe(401)
    expect(lost).toHaveBeenCalledOnce()
    expect(env.server.calls.filter((c) => c.path === '/deals')).toHaveLength(1) // sin reintento
  })

  it('la renovación nunca reutiliza un refresh token ya rotado', async () => {
    env.clock.now += 15 * 60_000
    await env.client.get('/a')
    env.clock.now += 15 * 60_000
    await env.client.get('/b')
    const sent = env.server.calls.filter((c) => c.path === '/auth/refresh').map((c) => (c.body as { refresh_token: string }).refresh_token)
    expect(sent).toEqual(['r1', 'r2'])
  })
})

describe('sesión', () => {
  it('con almacenamiento síncrono conoce la sesión desde el arranque', () => {
    expect(setup({ refreshToken: 'r9' }).client.session.active()).toBe(true)
    expect(setup().client.session.active()).toBe(false)
  })

  it('al recargar solo queda el refresh token: lo cambia por un par nuevo', async () => {
    const env = setup()
    const first = env.server.issue()
    env.storage.value = first.refresh_token
    await env.client.session.load()

    expect(await env.client.session.refresh()).toBe(true)
    expect(env.client.session.accessToken()).toBe('a2')
    expect(env.storage.value).toBe('r2')
  })

  it('sin refresh token no intenta renovar', async () => {
    const env = setup()
    expect(await env.client.session.refresh()).toBe(false)
    expect(env.server.calls).toHaveLength(0)
  })

  it('cerrar sesión revoca en el servidor y borra los tokens locales', async () => {
    const env = setup()
    await env.client.session.save(env.server.issue())

    await env.client.session.end()

    expect(env.server.calls.at(-1)).toMatchObject({ path: '/auth/logout', body: { refresh_token: 'r1' }, auth: null })
    expect(env.storage.value).toBeNull()
    expect(env.client.session.accessToken()).toBeNull()
    expect(env.client.session.active()).toBe(false)
  })

  it('cerrar sesión sin red igual borra los tokens locales', async () => {
    const env = setup()
    await env.client.session.save(env.server.issue())
    env.server.down = true
    await env.client.session.end()
    expect(env.storage.value).toBeNull()
  })
})

describe('peticiones y errores', () => {
  it('envía el idioma de la interfaz y no adjunta token en login', async () => {
    const env = setup({ lang: 'en' })
    const r = await env.client.login({ email: 'demo@orbita.dev', password: 'x' })
    expect('user' in r).toBe(true)
    expect(env.server.calls[0]).toMatchObject({ method: 'POST', path: '/auth/login', auth: null, lang: 'en' })
  })

  it('usa el mensaje y el código del servidor', async () => {
    const env = setup()
    await env.client.session.save(env.server.issue())
    const err = (await env.client.post('/conflict').catch((e: unknown) => e)) as ApiError
    expect(err).toMatchObject({ status: 409, message: 'el documento ya está facturado', code: 'already_invoiced' })
  })

  it('sin mensaje del servidor usa el texto traducido del cliente', async () => {
    const env = setup()
    await env.client.session.save(env.server.issue())
    const err = (await env.client.get('/boom').catch((e: unknown) => e)) as ApiError
    expect(err).toMatchObject({ status: 500, message: 'Error 500' })
  })

  it('sin red lanza ApiError con estado 0', async () => {
    const env = setup()
    env.server.down = true
    const err = (await env.client.wake().catch((e: unknown) => e)) as ApiError
    expect(err).toMatchObject({ status: 0, message: 'sin conexión' })
  })
})

const sse = (event: string, data: unknown) => `event: ${event}\ndata: ${JSON.stringify(data)}\n\n`

describe('asistente en streaming', () => {
  const question = { messages: [{ role: 'user' as const, content: '¿Cuánto vendí?' }] }

  it('entrega texto, descartes y herramientas en orden y resuelve con la respuesta completa', async () => {
    const env = setup()
    await env.client.session.save(env.server.issue())
    env.server.streamBody =
      sse('delta', { text: 'Déjame ' }) +
      sse('reset', {}) +
      sse('step', { tool: 'resumen_ventas', args: { desde: '2026-12-01' }, ok: true }) +
      sse('delta', { text: 'Vendiste ' }) +
      sse('delta', { text: '$ 1.000.' }) +
      sse('done', { answer: 'Vendiste $ 1.000.', steps: [{ tool: 'resumen_ventas', args: {}, ok: true }] })

    const seen: string[] = []
    const res = await env.client.chatStream(question, {
      onDelta: (t) => seen.push(`delta:${t}`),
      onReset: () => seen.push('reset'),
      onStep: (s) => seen.push(`step:${s.tool}`),
    })

    expect(seen).toEqual(['delta:Déjame ', 'reset', 'step:resumen_ventas', 'delta:Vendiste ', 'delta:$ 1.000.'])
    expect(res.answer).toBe('Vendiste $ 1.000.')
    const call = env.server.calls.find((c) => c.path === '/ai/chat/stream')
    expect(call).toMatchObject({ method: 'POST', auth: 'Bearer a1', body: question })
  })

  it('un evento de error se lanza como ApiError con el mensaje del servidor', async () => {
    const env = setup()
    await env.client.session.save(env.server.issue())
    env.server.streamBody = sse('step', { tool: 'x', args: {}, ok: false }) + sse('error', { error: 'el proveedor de IA no respondió' })
    const err = await env.client.chatStream(question).catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect(err).toMatchObject({ status: 502, message: 'el proveedor de IA no respondió' })
  })

  it('los errores antes del flujo conservan su código HTTP', async () => {
    const env = setup()
    await env.client.session.save(env.server.issue())
    env.server.streamBody = null
    const err = await env.client.chatStream(question).catch((e: unknown) => e)
    expect(err).toMatchObject({ status: 503, message: 'el asistente está ocupado' })
  })

  it('renueva el token tras un 401 y reintenta', async () => {
    const env = setup()
    await env.client.session.save(env.server.issue())
    env.server.revokeAccess()
    env.server.streamBody = sse('done', { answer: 'ok', steps: [] })
    expect((await env.client.chatStream(question)).answer).toBe('ok')
    expect(env.server.refreshCalls()).toBe(1)
  })

  it('un flujo que se corta sin done es un error', async () => {
    const env = setup()
    await env.client.session.save(env.server.issue())
    env.server.streamBody = sse('delta', { text: 'a medias' })
    await expect(env.client.chatStream(question)).rejects.toMatchObject({ status: 502, message: 'Error 502' })
  })
})

describe('qs', () => {
  it.each([
    [{}, ''],
    [{ q: 'ana', page: 2 }, '?q=ana&page=2'],
    [{ q: '', kind: undefined, x: null, open: false }, ''],
    [{ open: true, q: 'a&b' }, '?open=true&q=a%26b'],
  ])('%o → %s', (params, want) => {
    expect(qs(params)).toBe(want)
  })
})
