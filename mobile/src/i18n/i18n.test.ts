import { beforeEach, describe, expect, it, vi } from 'vitest'
import { en } from './en'

const locales = vi.hoisted(() => ({ value: [] as { languageCode: string | null }[] | Error }))
vi.mock('expo-localization', () => ({
  getLocales: () => {
    if (locales.value instanceof Error) throw locales.value
    return locales.value
  },
}))

// El idioma inicial se decide al cargar el módulo: cada prueba lo importa de nuevo.
async function load(value: { languageCode: string | null }[] | Error) {
  locales.value = value
  vi.resetModules()
  return import('./index')
}

beforeEach(() => {
  locales.value = []
})

describe('idioma del dispositivo', () => {
  it.each([
    [['es'], 'es'],
    [['en'], 'en'],
    [['pt', 'es'], 'es'],
    [['de', null], 'en'],
  ])('%o → %s', async (codes, want) => {
    const i18n = await load(codes.map((languageCode) => ({ languageCode })))
    expect(i18n.getLang()).toBe(want)
  })

  it('si el sistema no informa el idioma usa inglés', async () => {
    const i18n = await load(new Error('sin módulo nativo'))
    expect(i18n.getLang()).toBe('en')
  })
})

describe('t, tn y setLang', () => {
  it('traduce, interpola y cae al español si falta la traducción', async () => {
    const i18n = await load([{ languageCode: 'en' }])
    expect(i18n.t('Error {status}', { status: 404 })).toBe(en['Error {status}']!.replace('{status}', '404'))
    expect(i18n.t('No existe en el catálogo')).toBe('No existe en el catálogo')
    expect(i18n.tn(2, '{n} factura', '{n} facturas')).toBe('2 facturas')
  })

  it('avisa a los suscriptores solo cuando cambia', async () => {
    const i18n = await load([{ languageCode: 'es' }])
    const fn = vi.fn()
    const off = i18n.onLangChange(fn)
    i18n.setLang('es')
    i18n.setLang('en')
    off()
    i18n.setLang('es')
    expect(fn).toHaveBeenCalledOnce()
    expect(i18n.locale()).toBe('es-CO')
  })
})

describe('catálogo inglés', () => {
  const placeholders = (s: string) => [...s.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort()

  it('cada traducción conserva las variables del original y no está vacía', () => {
    const broken = Object.entries(en).filter(([es, tr]) => tr.trim() === '' || placeholders(es).join() !== placeholders(tr).join())
    expect(broken).toEqual([])
  })
})
