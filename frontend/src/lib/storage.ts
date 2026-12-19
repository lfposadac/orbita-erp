// Registro de todo lo que Órbita guarda en el navegador. Es la fuente de la
// política de cookies, del aviso y del panel de privacidad: si se agrega una
// clave, se declara aquí con su categoría.
//
// Hoy todo es estrictamente necesario. Si algún día se agrega una categoría
// opcional (analítica, por ejemplo), `optionalCategories` deja de estar vacío,
// el aviso pasa a pedir permiso con «Aceptar» y «Rechazar» igual de visibles y
// nada opcional se activa sin un sí explícito (`allowed()` devuelve false).
import { t } from '../i18n'

export type StorageCategory = 'necessary'

export interface StoredItem {
  key: string
  where: 'session' | 'local'
  category: StorageCategory
  purpose: () => string
}

export const storedItems: StoredItem[] = [
  { key: 'orbita.refresh', where: 'session', category: 'necessary', purpose: () => t('Mantiene tu sesión al recargar la página. Se borra al cerrar la pestaña o la sesión.') },
  { key: 'orbita.lang', where: 'local', category: 'necessary', purpose: () => t('Recuerda el idioma que elegiste.') },
  { key: 'orbita.notice', where: 'local', category: 'necessary', purpose: () => t('Recuerda que ya viste el aviso de almacenamiento.') },
]

/** Categorías que requieren consentimiento. Vacía: Órbita no usa nada opcional. */
export const optionalCategories: string[] = []

const NOTICE_KEY = 'orbita.notice'
const NOTICE_VERSION = '1'
const CONSENT_KEY = 'orbita.consent'

function local(): Storage | null {
  try {
    return window.localStorage
  } catch {
    return null
  }
}

export const notice = {
  seen: () => local()?.getItem(NOTICE_KEY) === NOTICE_VERSION,
  dismiss: () => local()?.setItem(NOTICE_KEY, NOTICE_VERSION),
}

/** ¿La persona aceptó esta categoría opcional? Sin decisión, la respuesta es no. */
export function allowed(category: string): boolean {
  if (!optionalCategories.includes(category)) return false
  try {
    const choices = JSON.parse(local()?.getItem(CONSENT_KEY) ?? '{}') as Record<string, boolean>
    return choices[category] === true
  } catch {
    return false
  }
}

/** Borra las preferencias guardadas en este navegador (no la sesión activa). */
export function clearPreferences() {
  const s = local()
  storedItems.filter((i) => i.where === 'local').forEach((i) => s?.removeItem(i.key))
  s?.removeItem(CONSENT_KEY)
}
