import { NavLink, Outlet } from 'react-router'
import { useAuth } from '../lib/auth'
import { roleLabel } from '../lib/format'
import { IconBox, IconCheck, IconDoc, IconGear, IconHome, IconPipeline, IconSpark, IconUsers, Logo } from './icons'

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

export function Layout() {
  const { me, logout } = useAuth()
  return (
    <div className="shell">
      <aside className="sidebar">
        <div className="brand">
          <Logo />
          <div>
            Órbita
            <small title={me?.company}>{me?.company}</small>
          </div>
        </div>
        <nav className="nav" aria-label="Principal">
          {sections.map((s) => (
            <div key={s.group ?? 'root'}>
              {s.group && <div className="nav-group">{s.group}</div>}
              {s.items.map((it) => (
                <NavLink key={it.to} to={it.to} end={'end' in it && it.end}>
                  <it.icon aria-hidden="true" />
                  {it.label}
                </NavLink>
              ))}
            </div>
          ))}
        </nav>
        <div className="sidebar-foot">
          <strong>{me?.name}</strong>
          {me && roleLabel[me.role]}
          <br />
          <button onClick={logout}>Cerrar sesión</button>
        </div>
      </aside>
      <main className="main">
        <Outlet />
      </main>
    </div>
  )
}

export function PageHead(props: { title: string; subtitle?: string; children?: React.ReactNode }) {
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
