import { useEffect, useState } from 'react'
import Markdown, { type Components } from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { Link, NavLink, useParams } from 'react-router'
import { useAuth } from '../../lib/auth'
import { author } from '../../lib/author'
import { isLegalSlug, legalDocs, loadLegal } from '../../legal/docs'
import { Logo } from '../../components/icons'
import { Skeleton } from '../../components/ui'
import { t } from '../../i18n'
import { LangSwitch, useLang } from '../../i18n/react'

const components: Components = {
  a: ({ href, children }) =>
    href?.startsWith('/') ? (
      <Link to={href}>{children}</Link>
    ) : (
      <a href={href} target="_blank" rel="noopener noreferrer">
        {children}
      </a>
    ),
  // Tablas con desplazamiento horizontal propio en pantallas angostas.
  table: ({ children }) => (
    <div className="table-scroll" tabIndex={0} role="region" aria-label={t('Tabla')}>
      <table>{children}</table>
    </div>
  ),
}

/** Documentos legales públicos (sin sesión): privacidad, términos, reembolsos y cookies. */
export default function LegalPage() {
  const { doc } = useParams()
  const { me } = useAuth()
  const { lang } = useLang()
  const slug = isLegalSlug(doc) ? doc : 'privacidad'
  const [loaded, setLoaded] = useState<{ key: string; text: string } | null>(null)
  const key = `${lang}/${slug}`
  const md = loaded?.key === key ? loaded.text : null

  useEffect(() => {
    let live = true
    loadLegal(slug).then((text) => live && setLoaded({ key: `${lang}/${slug}`, text }))
    return () => {
      live = false
    }
  }, [slug, lang])

  useEffect(() => {
    const title = legalDocs().find((d) => d.slug === slug)?.title
    document.title = `${title} · Órbita`
    return () => {
      document.title = t('Órbita | ERP y CRM')
    }
  }, [slug, lang])

  return (
    <div className="legal">
      <a className="skip-link" href="#legal-doc">
        {t('Saltar al contenido')}
      </a>
      <header className="row" style={{ justifyContent: 'space-between', alignItems: 'center' }}>
        <Link to="/" className="brand" style={{ padding: 0 }} aria-label={t('Órbita, ir al inicio')}>
          <Logo /> <span translate="no">Órbita</span>
        </Link>
        <LangSwitch />
      </header>
      <nav className="legal-nav" aria-label={t('Documentos legales')}>
        {legalDocs().map((d) => (
          <NavLink key={d.slug} to={`/legal/${d.slug}`}>
            {d.title}
          </NavLink>
        ))}
      </nav>
      <article id="legal-doc" className="legal-doc" tabIndex={-1}>
        {md === null ? <Skeleton rows={8} label={t('Cargando documento…')} /> : <Markdown remarkPlugins={[remarkGfm]} skipHtml components={components}>{md}</Markdown>}
      </article>
      <p className="small muted">
        {t('¿Preguntas o solicitudes sobre tus datos?')} <a href={`mailto:${author.email}`}>{author.email}</a>
      </p>
      <Link to="/" className="btn primary">
        {me ? t('Volver a la aplicación') : t('Ir al inicio')}
      </Link>
    </div>
  )
}
