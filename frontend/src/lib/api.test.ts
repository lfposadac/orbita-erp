import { afterEach, describe, expect, it, vi } from 'vitest'

afterEach(() => sessionStorage.clear())

describe('cliente de la web', () => {
  it('no envía cookies ni Referer y pide los errores en el idioma de la interfaz', async () => {
    localStorage.setItem('orbita.lang', 'en')
    const fetch = vi.fn(async () => new Response(JSON.stringify({ status: 'ok' }), { status: 200 }))
    vi.stubGlobal('fetch', fetch)
    vi.resetModules()
    const { api } = await import('./api')

    await api.wake()

    const [url, init] = fetch.mock.calls[0] as unknown as [string, RequestInit]
    expect(url).toBe('/api/health')
    expect(init.credentials).toBe('omit')
    expect(init.referrerPolicy).toBe('no-referrer')
    expect(new Headers(init.headers).get('Accept-Language')).toBe('en')
    localStorage.clear()
  })

  it('sin red muestra un mensaje traducido', async () => {
    localStorage.setItem('orbita.lang', 'es')
    vi.stubGlobal('fetch', vi.fn(async () => Promise.reject(new TypeError('Failed to fetch'))))
    vi.resetModules()
    const { api, ApiError } = await import('./api')

    const err = await api.wake().catch((e: unknown) => e)

    expect(err).toBeInstanceOf(ApiError)
    expect((err as InstanceType<typeof ApiError>).message).toBe('No hay conexión con el servidor.')
    localStorage.clear()
  })
})
