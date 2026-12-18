// Internacionalización ligera, sin dependencias.
//
// Patrón «msgid» (como gettext): el texto en español ES la clave. Así el
// código se lee en el idioma de referencia, no hay que inventar nombres de
// claves y, si falta una traducción, se ve el español en vez de una clave
// rota. `npm run i18n:check` (incluido en `npm run lint`) falla si un t('…')
// no tiene su traducción en en.ts.
//
// El idioma inicial es el del navegador (navigator.languages). Si la persona
// lo cambia con el selector ES/EN, la elección se recuerda en localStorage.
import { en } from './en'

export type Lang = 'es' | 'en'
export const LANGS: Lang[] = ['es', 'en']
const STORAGE_KEY = 'orbita.lang'

/** Primer idioma soportado de la lista del navegador; si no hay ninguno, inglés. */
export function browserLang(langs: readonly string[] = navigator.languages ?? [navigator.language]): Lang {
  for (const l of langs) {
    const base = l.toLowerCase().slice(0, 2)
    if (base === 'es' || base === 'en') return base
  }
  return 'en'
}

function initialLang(): Lang {
  try {
    const saved = localStorage.getItem(STORAGE_KEY)
    if (saved === 'es' || saved === 'en') return saved
  } catch {
    /* sin almacenamiento */
  }
  return browserLang()
}

let current: Lang = initialLang()
const listeners = new Set<() => void>()

export const getLang = () => current
export const locale = () => (current === 'en' ? 'en-US' : 'es-CO')

type Vars = Record<string, string | number>

/** Traduce un texto escrito en español. Admite variables: t('Hola, {name}.', { name }). */
export function t(msg: string, vars?: Vars): string {
  const out = current === 'en' ? (en[msg] ?? msg) : msg
  return vars ? out.replace(/\{(\w+)\}/g, (m, k: string) => (k in vars ? String(vars[k]) : m)) : out
}

/** Singular o plural según n: tn(n, '{n} factura', '{n} facturas'). */
export function tn(n: number, one: string, many: string, vars?: Vars): string {
  return t(n === 1 ? one : many, { n, ...vars })
}

export function setLang(l: Lang) {
  if (l === current) return
  current = l
  try {
    localStorage.setItem(STORAGE_KEY, l)
  } catch {
    /* sin almacenamiento: dura lo que dure la pestaña */
  }
  listeners.forEach((fn) => fn())
}

/** Se suscribe a cambios de idioma; devuelve la función para desuscribirse. */
export function onLangChange(fn: () => void): () => void {
  listeners.add(fn)
  return () => {
    listeners.delete(fn)
  }
}

if (typeof document !== 'undefined') document.documentElement.lang = current
