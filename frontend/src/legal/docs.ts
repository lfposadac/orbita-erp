import { author } from '../lib/author'
import { getLang, locale, t } from '../i18n'
import { LEGAL_VERSION } from './version'

// Documentos legales: Markdown versionado por idioma en src/legal/<idioma>/.
// Son contenido, no textos de interfaz, así que no pasan por t(); cada idioma
// tiene su archivo completo. Los datos del responsable salen de lib/author.ts.

export type LegalSlug = 'privacidad' | 'terminos' | 'reembolsos' | 'cookies'

export const legalDocs = (): { slug: LegalSlug; title: string }[] => [
  { slug: 'privacidad', title: t('Privacidad') },
  { slug: 'terminos', title: t('Términos') },
  { slug: 'reembolsos', title: t('Reembolsos') },
  { slug: 'cookies', title: t('Cookies') },
]

const files = import.meta.glob<string>('./*/*.md', { query: '?raw', import: 'default' })

export function isLegalSlug(s: string | undefined): s is LegalSlug {
  return !!s && legalDocs().some((d) => d.slug === s)
}

/** Carga el documento en el idioma actual (o en español) con los datos del responsable. */
export async function loadLegal(slug: LegalSlug): Promise<string> {
  const lang = getLang()
  const load = files[`./${lang}/${slug}.md`] ?? files[`./es/${slug}.md`]
  if (!load) throw new Error(`documento legal inexistente: ${slug}`)
  const md = await load()
  const date = new Intl.DateTimeFormat(locale(), { dateStyle: 'long', timeZone: 'UTC' }).format(new Date(`${LEGAL_VERSION}T12:00:00Z`))
  const vars: Record<string, string> = {
    version: LEGAL_VERSION,
    fecha: date,
    responsable: author.name,
    correo: author.email,
    ciudad: author.legal.domicile,
    direccion: author.legal.address || t('Pendiente de publicación'),
    telefono: author.legal.phone || t('Pendiente de publicación'),
  }
  return md.replace(/\{\{(\w+)\}\}/g, (m, k: string) => vars[k] ?? m)
}
