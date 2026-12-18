import { Link } from 'react-router'
import { useAuth } from '../../lib/auth'
import { author } from '../../lib/author'
import { ExternalLink } from '../../components/ui'
import { Logo } from '../../components/icons'

const highlights = [
  ['Backend', 'Go con arquitectura de monolito modular, PostgreSQL y migraciones embebidas.'],
  ['Multiempresa', 'Aislamiento por tenant y pruebas que intentan cruzar datos entre empresas.'],
  ['Concurrencia', 'Inventario sin sobreventa: bloqueos de fila, probado con pedidos simultáneos.'],
  ['Seguridad', 'Rate limiting resistente a IP falsificadas, bloqueo por cuenta, CSP, sesión con expiración e inactividad.'],
  ['IA', 'Asistente agnóstico de proveedor (Ollama, OpenAI, Groq) con herramientas de solo lectura.'],
  ['Frontend', 'React 19 + TypeScript en web y React Native con Expo en móvil.'],
  ['Calidad', 'CI con pruebas de integración, gosec, govulncheck, Docker distroless y ADRs.'],
]

/** Página pública del autor: accesible sin sesión, enlazada desde el login y el menú. */
export default function AuthorPage() {
  const { me } = useAuth()
  return (
    <div className="author">
      <Link to="/" className="brand" style={{ padding: 0 }}>
        <Logo /> <span translate="no">Órbita</span>
      </Link>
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
          <h2>Contacto</h2>
        </div>
        <ul className="panel-list">
          <li>
            <span className="muted">Correo</span>
            <a href={`mailto:${author.email}?subject=${encodeURIComponent('Contacto desde Órbita')}`}>{author.email}</a>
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
          <h2>Sobre Órbita</h2>
          <ExternalLink href={author.repo} className="small">
            Código fuente
          </ExternalLink>
        </div>
        <ul className="panel-list">
          {highlights.map(([k, v]) => (
            <li key={k} style={{ justifyContent: 'flex-start', alignItems: 'baseline' }}>
              <strong style={{ minWidth: 120 }}>{k}</strong>
              <span className="muted">{v}</span>
            </li>
          ))}
        </ul>
      </section>

      <div className="row">
        <Link to="/" className="btn primary">
          {me ? 'Volver a la aplicación' : 'Probar la demo'}
        </Link>
        <a className="btn" href={`${import.meta.env.BASE_URL}app/`}>
          Ver la versión móvil (Expo)
        </a>
      </div>
    </div>
  )
}
