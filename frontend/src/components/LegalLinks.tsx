import { Link } from 'react-router'
import { legalDocs } from '../legal/docs'
import { t } from '../i18n'

/** Enlaces a los documentos legales: pie del login, de la página del autor y del menú. */
export function LegalLinks({ className = '' }: { className?: string }) {
  return (
    <nav className={`legal-links ${className}`} aria-label={t('Documentos legales')}>
      {legalDocs().map((d) => (
        <Link key={d.slug} to={`/legal/${d.slug}`}>
          {d.title}
        </Link>
      ))}
    </nav>
  )
}
