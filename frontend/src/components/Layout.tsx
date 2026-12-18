import { useEffect, useState, type ReactNode } from 'react'
import { Link, NavLink, Outlet, useLocation } from 'react-router'
import { useAuth } from '../lib/auth'
import { author } from '../lib/author'
import { roleLabel } from '../lib/format'
import { preloadByPath } from '../lib/routes'
import { CommandPalette } from './CommandPalette'
import { ErrorBoundary, Modal } from './ui'
import { IconBox, IconCheck, IconDoc, IconGear, IconHome, IconPipeline, IconSearch, IconSpark, IconUsers, Logo } from './icons'

const sections = [
  { group: null, items: [{ to: '/', label: 'Inicio', icon: IconHome, end: true }] },
  {
    group: 'Comercial',
    items: [
      { to: '/contactos', label: 'Contactos', icon: IconUsers },
      { to: '/pipeline', label: 'Pipeline', icon: IconPipeline },
      { to: '/actividades', label: 'Actividades', icon: IconCheck },
    ],
  },
  {
    group: 'Operación',
    items: [
      { to: '/ventas', label: 'Ventas', icon: IconDoc },
      { to: '/productos', label: 'Productos', icon: IconBox },
    ],
  },
  {
    group: 'Análisis',
    items: [
      { to: '/asistente', label: 'Asistente', icon: IconSpark },
      { to: '/ajustes', label: 'Ajustes', icon: IconGear },
    ],
  },
]

const isMac = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform)

export function Layout() {
  const { me, logout, idleWarning, stayActive, expiresAt } = useAuth()
  const location = useLocation()
  const [paletteOpen, setPaletteOpen] = useState(false)

  // Ctrl/⌘ + K abre la paleta desde cualquier pantalla.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        setPaletteOpen((o) => !o)
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])

  const expires = expiresAt ? new Date(expiresAt).toLocaleTimeString('es-CO', { hour: 'numeric', minute: '2-digit' }) : null

  return (
    <div className="shell">
      <a href="#contenido" className="skip-link">
        Saltar al contenido
      </a>
      <aside className="sidebar">
        <div className="brand">
          <Logo />
          <div>
            <span translate="no">Órbita</span>
            <small title={me?.company}>{me?.company}</small>
          </div>
        </div>
        <button className="search-trigger" onClick={() => setPaletteOpen(true)} aria-keyshortcuts={isMac ? 'Meta+K' : 'Control+K'}>
          <IconSearch width={16} height={16} aria-hidden="true" />
          Buscar…
          <kbd aria-hidden="true">{isMac ? '⌘' : 'Ctrl'}&nbsp;K</kbd>
        </button>
        <nav className="nav" aria-label="Principal">
          {sections.map((s) => (
            <div key={s.group ?? 'root'}>
              {s.group && <div className="nav-group">{s.group}</div>}
              {s.items.map((it) => (
                <NavLink
                  key={it.to}
                  to={it.to}
                  end={'end' in it && it.end}
                  onMouseEnter={() => preloadByPath[it.to]?.preload()}
                  onFocus={() => preloadByPath[it.to]?.preload()}
                >
                  <it.icon aria-hidden="true" />
                  {it.label}
                </NavLink>
              ))}
            </div>
          ))}
        </nav>
        <div className="sidebar-foot">
          <strong>{me?.name}</strong>
          <span>{me && roleLabel[me.role]}</span>
          {expires && (
            <span className="session-pill" title="La sesión se cierra sola al vencer el token o tras 30 minutos sin actividad">
              Sesión segura hasta las {expires}
            </span>
          )}
          <button className="linklike" onClick={() => logout()}>
            Cerrar sesión
          </button>
          <Link to="/autor" className="small" style={{ marginTop: 8 }}>
            Hecho por {author.name}
          </Link>
        </div>
      </aside>
      <main className="main" id="contenido" tabIndex={-1}>
        <ErrorBoundary resetKey={location.pathname}>
          <Outlet />
        </ErrorBoundary>
      </main>
      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} />
      <Modal
        open={idleWarning}
        onClose={stayActive}
        title="¿Sigues ahí?"
        footer={
          <>
            <button className="btn" onClick={() => logout()}>
              Cerrar sesión
            </button>
            <button className="btn primary" onClick={stayActive}>
              Seguir trabajando
            </button>
          </>
        }
      >
        <p>Por seguridad cerraremos tu sesión en unos minutos si no hay actividad.</p>
      </Modal>
    </div>
  )
}

export function PageHead(props: { title: string; subtitle?: string; children?: ReactNode }) {
  return (
    <header className="page-head">
      <div>
        <h1>{props.title}</h1>
        {props.subtitle && <p>{props.subtitle}</p>}
      </div>
      {props.children && <div className="row">{props.children}</div>}
    </header>
  )
}
