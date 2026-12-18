// Internacionalización ligera, sin dependencias de traducción (igual que la web).
//
// Patrón «msgid»: el texto en español ES la clave; en.ts tiene la versión en
// inglés. `npm run i18n:check` falla si un t('…') no tiene traducción.
//
// Idioma inicial: el del dispositivo (expo-localization: idioma del teléfono
// o del navegador). Si la persona lo cambia en «Más», se recuerda.
import { getLocales } from 'expo-localization'
import { en } from './en'

export type Lang = 'es' | 'en'
export const LANGS: Lang[] = ['es', 'en']

/** Primer idioma soportado de las preferencias del dispositivo; si no hay ninguno, inglés. */
export function deviceLang(): Lang {
  try {
    for (const l of getLocales()) {
      const base = (l.languageCode ?? '').toLowerCase()
      if (base === 'es' || base === 'en') return base
    }
  } catch {
    /* sin información de idioma */
  }
  return 'en'
}

let current: Lang = deviceLang()
const listeners = new Set<() => void>()

export const getLang = () => current
export const locale = () => (current === 'en' ? 'en-US' : 'es-CO')

type Vars = Record<string, string | number>

export function t(msg: string, vars?: Vars): string {
  const out = current === 'en' ? (en[msg] ?? msg) : msg
  return vars ? out.replace(/\{(\w+)\}/g, (m, k: string) => (k in vars ? String(vars[k]) : m)) : out
}

export function tn(n: number, one: string, many: string, vars?: Vars): string {
  return t(n === 1 ? one : many, { n, ...vars })
}

export function setLang(l: Lang) {
  if (l === current) return
  current = l
  listeners.forEach((fn) => fn())
}

export function onLangChange(fn: () => void): () => void {
  listeners.add(fn)
  return () => {
    listeners.delete(fn)
  }
}
