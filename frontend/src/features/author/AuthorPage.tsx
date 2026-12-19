import { Link } from 'react-router'
import { useAuth } from '../../lib/auth'
import { author } from '../../lib/author'
import { ExternalLink } from '../../components/ui'
import { Logo } from '../../components/icons'
import { LegalLinks } from '../../components/LegalLinks'
import { t } from '../../i18n'
import { LangSwitch } from '../../i18n/react'

const highlights = () => [
  [t('Backend'), t('Go con arquitectura de monolito modular, PostgreSQL y migraciones embebidas.')],
  [t('Multiempresa'), t('Aislamiento por tenant y pruebas que intentan cruzar datos entre empresas.')],
  [t('Concurrencia'), t('Inventario sin sobreventa: bloqueos de fila, probado con pedidos simultáneos.')],
  [t('Seguridad'), t('Access y refresh tokens con rotación, rate limiting resistente a IP falsificadas, bloqueo por cuenta y CSP.')],
  [t('IA'), t('Asistente compatible con cualquier API tipo OpenAI (Ollama, OpenAI, Groq…), con herramientas de solo lectura.')],
  [t('Frontend'), t('React 19 + TypeScript en web y React Native con Expo en móvil.')],
  [t('Calidad'), t('CI con pruebas de integración, gosec, govulncheck, Docker distroless y ADRs.')],
]

/** Página pública del autor: accesible sin sesión, enlazada desde el login y el menú. */
export default function AuthorPage() {
  const { me } = useAuth()
  return (
    <div className="author">
      <div className="row" style={{ justifyContent: 'space-between', alignItems: 'center' }}>
        <Link to="/" className="brand" style={{ padding: 0 }} aria-label={t('Órbita, ir al inicio')}>
          <Logo /> <span translate="no">Órbita</span>
        </Link>
        <LangSwitch />
      </div>
      <section className="author-hero">
        <div className="monogram" aria-hidden="true">
          {author.initials}
        </div>
        <div>
          <h1>{author.name}</h1>
          <p style={{ color: '#f9a8d4', fontWeight: 600, marginTop: 6 }}>{author.title}</p>
          <p className="muted">{author.stack}</p>
          <p className="muted">{author.city}</p>
        </div>
      </section>

      <section className="panel">
        <div className="panel-head">
          <h2>{t('Contacto')}</h2>
        </div>
        <ul className="panel-list">
          <li>
            <span className="muted">{t('Correo')}</span>
            <a href={`mailto:${author.email}?subject=${encodeURIComponent(t('Contacto desde Órbita'))}`}>{author.email}</a>
          </li>
          <li>
            <span className="muted">LinkedIn</span>
            <ExternalLink href={author.linkedin}>luis-fernando-posada-cano</ExternalLink>
          </li>
          <li>
            <span className="muted">GitHub</span>
            <ExternalLink href={author.github}>lfposadac</ExternalLink>
          </li>
        </ul>
      </section>

      <section className="panel">
        <div className="panel-head">
          <h2>{t('Sobre Órbita')}</h2>
          <ExternalLink href={author.repo} className="small">
            {t('Código fuente')}
          </ExternalLink>
        </div>
        <ul className="panel-list">
          {highlights().map(([k, v]) => (
            <li key={k} style={{ justifyContent: 'flex-start', alignItems: 'baseline' }}>
              <strong style={{ minWidth: 120 }}>{k}</strong>
              <span className="muted">{v}</span>
            </li>
          ))}
        </ul>
      </section>

      <div className="row">
        <Link to="/" className="btn primary">
          {me ? t('Volver a la aplicación') : t('Probar la demo')}
        </Link>
        <a className="btn" href={`${import.meta.env.BASE_URL}app/`}>
          {t('Ver la versión móvil (Expo)')}
        </a>
      </div>
      <LegalLinks />
    </div>
  )
}
