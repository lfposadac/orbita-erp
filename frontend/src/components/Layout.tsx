import { useEffect, useState, type ReactNode } from 'react'
import { Link, NavLink, Outlet, useLocation } from 'react-router'
import { useAuth } from '../lib/auth'
import { author } from '../lib/author'
import { roleLabel } from '../lib/format'
import { t } from '../i18n'
import { LangSwitch } from '../i18n/react'
import { preloadByPath } from '../lib/routes'
import { CommandPalette } from './CommandPalette'
import { ErrorBoundary, Modal } from './ui'
import { Gates } from './Gates'
import { LegalLinks } from './LegalLinks'
import { IconBox, IconCheck, IconTruck, IconDoc, IconGear, IconHome, IconPipeline, IconSearch, IconSpark, IconUsers, Logo } from './icons'

const sections = () => [
  { group: null, items: [{ to: '/', label: t('Inicio'), icon: IconHome, end: true }] },
  {
    group: t('Comercial'),
    items: [
      { to: '/contactos', label: t('Contactos'), icon: IconUsers },
      { to: '/pipeline', label: t('Pipeline'), icon: IconPipeline },
      { to: '/actividades', label: t('Actividades'), icon: IconCheck },
    ],
  },
  {
    group: t('Operación'),
    items: [
      { to: '/ventas', label: t('Ventas'), icon: IconDoc },
      { to: '/compras', label: t('Compras'), icon: IconTruck },
      { to: '/productos', label: t('Productos'), icon: IconBox },
    ],
  },
  {
    group: t('Análisis'),
    items: [
      { to: '/asistente', label: t('Asistente'), icon: IconSpark },
      { to: '/ajustes', label: t('Ajustes'), icon: IconGear },
    ],
  },
]

const isMac = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform)

export function Layout() {
  const { me, logout, idleWarning, stayActive } = useAuth()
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


  return (
    <div className="shell">
      <a href="#contenido" className="skip-link">
        {t('Saltar al contenido')}
      </a>
      <aside className="sidebar">
        {/* El nombre accesible empieza por el texto visible (WCAG 2.5.3) */}
        <Link to="/" className="brand" title={t('Ir al inicio')}>
          <Logo />
          <div>
            <span translate="no">Órbita</span>
            <small title={me?.company}>{me?.company}</small>
            <span className="sr-only">{t(', ir al inicio')}</span>
          </div>
        </Link>
        <button className="search-trigger" onClick={() => setPaletteOpen(true)} aria-keyshortcuts={isMac ? 'Meta+K' : 'Control+K'}>
          <IconSearch width={16} height={16} aria-hidden="true" />
          {t('Buscar…')}
          <kbd aria-hidden="true">{isMac ? '⌘' : 'Ctrl'}&nbsp;K</kbd>
        </button>
        <div className="mobile-tools">
          <LangSwitch />
          <button className="btn small" onClick={() => logout()}>
            {t('Salir')}
          </button>
        </div>
        <nav className="nav" aria-label={t('Principal')}>
          {sections().map((s) => (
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
          <span>{me && roleLabel(me.role)}</span>
          <span className="session-pill" title={t('Token de acceso de 15 minutos que se renueva solo; la sesión se cierra tras 30 minutos sin actividad')}>
            {t('Sesión con renovación automática')}
          </span>
          <button className="linklike" onClick={() => logout()}>
            {t('Cerrar sesión')}
          </button>
          <Link to="/autor" className="small" style={{ marginTop: 8 }}>
            {t('Hecho por {name}', { name: author.name })}
          </Link>
          <LangSwitch className="foot-lang" />
          <LegalLinks className="small" />
        </div>
      </aside>
      <main className="main" id="contenido" tabIndex={-1}>
        <ErrorBoundary resetKey={location.pathname}>
          <Gates>
            <Outlet />
          </Gates>
        </ErrorBoundary>
      </main>
      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} />
      <Modal
        open={idleWarning}
        onClose={stayActive}
        title={t('¿Sigues ahí?')}
        footer={
          <>
            <button className="btn" onClick={() => logout()}>
              {t('Cerrar sesión')}
            </button>
            <button className="btn primary" onClick={stayActive}>
              {t('Seguir trabajando')}
            </button>
          </>
        }
      >
        <p>{t('Por seguridad cerraremos tu sesión en unos minutos si no hay actividad.')}</p>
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
