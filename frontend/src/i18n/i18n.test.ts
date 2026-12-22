import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { en } from './en'

// El idioma inicial se decide al cargar el módulo: cada prueba lo importa de nuevo.
async function load(opts: { saved?: string; languages?: string[] } = {}) {
  vi.resetModules()
  if (opts.saved) localStorage.setItem('orbita.lang', opts.saved)
  if (opts.languages) vi.spyOn(navigator, 'languages', 'get').mockReturnValue(opts.languages)
  return import('./index')
}

beforeEach(() => localStorage.clear())
afterEach(() => localStorage.clear())

describe('idioma inicial', () => {
  it.each([
    [['es-CO', 'en-US'], 'es'],
    [['en-GB'], 'en'],
    [['fr-FR', 'es-MX'], 'es'],
    [['de-DE', 'fr-FR'], 'en'],
  ])('navegador %o → %s', async (languages, want) => {
    const i18n = await load({ languages })
    expect(i18n.getLang()).toBe(want)
    expect(document.documentElement.lang).toBe(want)
  })

  it('la elección guardada gana sobre el navegador', async () => {
    const i18n = await load({ saved: 'en', languages: ['es-CO'] })
    expect(i18n.getLang()).toBe('en')
  })

  it('ignora un valor guardado que no es un idioma soportado', async () => {
    const i18n = await load({ saved: 'xx', languages: ['es-CO'] })
    expect(i18n.getLang()).toBe('es')
  })
})

describe('t y tn', () => {
  it('en español devuelve el texto tal cual; en inglés, su traducción', async () => {
    const i18n = await load({ saved: 'es' })
    expect(i18n.t('No hay conexión con el servidor.')).toBe('No hay conexión con el servidor.')
    i18n.setLang('en')
    expect(i18n.t('No hay conexión con el servidor.')).toBe(en['No hay conexión con el servidor.'])
  })

  it('sin traducción muestra el español, nunca una clave rota', async () => {
    const i18n = await load({ saved: 'en' })
    expect(i18n.t('Texto que no existe en el catálogo')).toBe('Texto que no existe en el catálogo')
  })

  it('interpola variables y deja intactas las que faltan', async () => {
    const i18n = await load({ saved: 'es' })
    expect(i18n.t('Error {status}', { status: 503 })).toBe('Error 503')
    expect(i18n.t('{a} y {b}', { a: 1 })).toBe('1 y {b}')
  })

  it('tn elige singular o plural', async () => {
    const i18n = await load({ saved: 'es' })
    expect(i18n.tn(1, '{n} factura', '{n} facturas')).toBe('1 factura')
    expect(i18n.tn(3, '{n} factura', '{n} facturas')).toBe('3 facturas')
    expect(i18n.tn(0, '{n} factura', '{n} facturas')).toBe('0 facturas')
  })
})

describe('setLang', () => {
  it('recuerda la elección, cambia el formato y avisa a los suscriptores', async () => {
    const i18n = await load({ saved: 'es' })
    const fn = vi.fn()
    const off = i18n.onLangChange(fn)

    i18n.setLang('en')
    i18n.setLang('en') // sin cambio: sin aviso

    expect(fn).toHaveBeenCalledOnce()
    expect(localStorage.getItem('orbita.lang')).toBe('en')
    expect(i18n.locale()).toBe('en-US')

    off()
    i18n.setLang('es')
    expect(fn).toHaveBeenCalledOnce()
    expect(i18n.locale()).toBe('es-CO')
  })
})

describe('catálogo inglés', () => {
  const placeholders = (s: string) => [...s.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort()

  it('cada traducción conserva las variables del original', () => {
    const broken = Object.entries(en).filter(([es, tr]) => placeholders(es).join() !== placeholders(tr).join())
    expect(broken).toEqual([])
  })

  it('no hay traducciones vacías', () => {
    expect(Object.entries(en).filter(([, tr]) => tr.trim() === '')).toEqual([])
  })
})
