import { Component, createContext, use, useCallback, useEffect, useRef, useState, type ErrorInfo, type ReactNode } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { statusLabel } from '../lib/format'
import { t } from '../i18n'
import { IconBack } from './icons'

// ---------- Modal (usa <dialog> nativo: foco atrapado y Esc gratis) ----------

export function Modal(props: {
  open: boolean
  title: string
  onClose: () => void
  children: ReactNode
  footer?: ReactNode
  wide?: boolean
}) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const d = ref.current
    if (!d) return
    if (props.open && !d.open) d.showModal()
    if (!props.open && d.open) d.close()
  }, [props.open])
  return (
    <dialog ref={ref} className={`modal${props.wide ? ' wide' : ''}`} onClose={props.onClose} aria-labelledby="modal-title">
      {props.open && (
        <>
          <div className="modal-head">
            <h2 id="modal-title">{props.title}</h2>
            <button className="btn ghost small" onClick={props.onClose} aria-label={t('Cerrar ventana')}>
              {t('Cerrar')}
            </button>
          </div>
          <div className="modal-body">{props.children}</div>
          {props.footer && <div className="modal-foot">{props.footer}</div>}
        </>
      )}
    </dialog>
  )
}

// ---------- Toasts ----------

interface Toast {
  id: number
  text: string
  kind: 'ok' | 'error'
}
const ToastCtx = createContext<(text: string, kind?: 'ok' | 'error') => void>(() => {})

export function ToastProvider({ children }: { children: ReactNode }) {
  const [items, setItems] = useState<Toast[]>([])
  const push = useCallback((text: string, kind: 'ok' | 'error' = 'ok') => {
    const id = Date.now() + Math.random()
    setItems((xs) => [...xs, { id, text, kind }])
    setTimeout(() => setItems((xs) => xs.filter((x) => x.id !== id)), 3800)
  }, [])
  return (
    <ToastCtx value={push}>
      {children}
      <div className="toasts" role="status" aria-live="polite">
        {items.map((toast) => (
          <div key={toast.id} className={`toast ${toast.kind === 'error' ? 'error' : ''}`}>
            {toast.text}
          </div>
        ))}
      </div>
    </ToastCtx>
  )
}

export const useToast = () => use(ToastCtx)

// ---------- piezas pequeñas ----------

export function Field(props: { label: string; children: ReactNode; hint?: string; full?: boolean }) {
  return (
    <label className={`field${props.full ? ' full' : ''}`}>
      <span>{props.label}</span>
      {props.children}
      {props.hint && <small>{props.hint}</small>}
    </label>
  )
}

export function Empty(props: { title: string; children?: ReactNode }) {
  return (
    <div className="empty">
      <strong>{props.title}</strong>
      {props.children}
    </div>
  )
}

export function ErrorBox({ error }: { error: unknown }) {
  if (!error) return null
  return (
    <div className="alert" role="alert">
      {error instanceof Error ? error.message : t('Algo salió mal.')}
    </div>
  )
}

const statusTone: Record<string, string> = {
  overdue: 'red', paid: 'green', accepted: 'green', delivered: 'green', invoiced: 'brand', converted: 'brand', confirmed: 'brand',
  sent: 'brand', partial: 'pink', issued: 'amber', rejected: 'red', cancelled: 'red', void: 'red', credited: 'brand',
}

export function StatusBadge({ status, overdue, kind }: { status: string; overdue?: boolean; kind?: string }) {
  if (overdue) return <span className="badge red">{t('Vencida')}</span>
  // Una nota crédito emitida no está pendiente de nada: ya corrigió su factura.
  if (kind === 'credit_note') return <span className="badge brand">{t('Emitida')}</span>
  return <span className={`badge ${statusTone[status] ?? ''}`}>{statusLabel(status)}</span>
}

export function Segmented<T extends string>(props: { value: T; options: { value: T; label: string }[]; onChange: (v: T) => void; label: string }) {
  return (
    <div className="segmented" role="group" aria-label={props.label}>
      {props.options.map((o) => (
        <button key={o.value} type="button" aria-pressed={props.value === o.value} onClick={() => props.onChange(o.value)}>
          {o.label}
        </button>
      ))}
    </div>
  )
}

/** Esqueleto de carga: reserva el espacio del contenido para evitar saltos de diseño. */
export function Skeleton({ rows = 5, label }: { rows?: number; label?: string }) {
  return (
    <div className="panel-body stack" style={{ gap: 12 }} role="status" aria-live="polite">
      <span className="sr-only" style={{ position: 'absolute', width: 1, height: 1, overflow: 'hidden', clip: 'rect(0 0 0 0)' }}>
        {label ?? t('Cargando…')}
      </span>
      {Array.from({ length: rows }, (_, i) => (
        <div key={i} className="skeleton" style={{ width: `${92 - ((i * 13) % 40)}%` }} aria-hidden="true" />
      ))}
    </div>
  )
}

/**
 * Enlace externo seguro: abre en otra pestaña con rel="noopener noreferrer"
 * (evita tabnabbing y no filtra la URL de la app en el Referer).
 */
export function ExternalLink({ href, children, className }: { href: string; children: ReactNode; className?: string }) {
  return (
    <a href={href} target="_blank" rel="noopener noreferrer" className={className}>
      {children}
    </a>
  )
}

/**
 * Límite de errores por ruta: un fallo de render en una pantalla no tumba toda la
 * aplicación, y el usuario puede reintentar sin recargar. No muestra el stack
 * (información interna); solo lo deja en la consola para quien depura.
 */
export class ErrorBoundary extends Component<{ children: ReactNode; resetKey?: string }, { failed: boolean }> {
  state = { failed: false }
  static getDerivedStateFromError() {
    return { failed: true }
  }
  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('Error de interfaz', error, info.componentStack)
  }
  componentDidUpdate(prev: { resetKey?: string }) {
    if (this.state.failed && prev.resetKey !== this.props.resetKey) this.setState({ failed: false })
  }
  render() {
    if (!this.state.failed) return this.props.children
    return (
      <div className="panel panel-body stack" role="alert" style={{ maxWidth: 560 }}>
        <h2>{t('Esta pantalla tuvo un problema')}</h2>
        <p className="muted">{t('El resto de la aplicación sigue funcionando. Reintenta, o vuelve al inicio si el problema continúa.')}</p>
        <div className="row">
          <button className="btn primary" onClick={() => this.setState({ failed: false })}>
            {t('Reintentar')}
          </button>
          <a className="btn" href={import.meta.env.BASE_URL}>
            {t('Ir al inicio')}
          </a>
        </div>
      </div>
    )
  }
}

/**
 * Botón «Volver». Si la persona llegó navegando dentro de la app, vuelve a la
 * pantalla anterior (conserva filtros y scroll); si entró directo por un
 * enlace, va a la lista de la sección (`to`). Nunca la saca de Órbita.
 */
export function BackLink({ to, label }: { to: string; label: string }) {
  const nav = useNavigate()
  const inApp = typeof window !== 'undefined' && (window.history.state as { idx?: number } | null)?.idx
  return (
    <Link
      to={to}
      className="back-link"
      onClick={(e) => {
        if (inApp) {
          e.preventDefault()
          nav(-1)
        }
      }}
    >
      <IconBack />
      {label}
    </Link>
  )
}

// ---------- Paginación ----------

/**
 * Pagina una lista en el cliente. La página vive en la URL (?page=2) cuando se
 * pasa `param`, así «Volver» regresa a la misma página; si no, en estado local.
 * Si cambian los filtros y la página queda fuera de rango, se ajusta sola.
 */
export function usePaged<T>(items: T[] | undefined, size = 10, param: string | null = 'page') {
  const [params, setParams] = useSearchParams()
  const [local, setLocal] = useState(1)
  const raw = param ? Number(params.get(param) ?? '1') : local
  const total = items?.length ?? 0
  const pages = Math.max(1, Math.ceil(total / size))
  const page = Math.min(Math.max(1, Number.isFinite(raw) ? Math.trunc(raw) : 1), pages)
  const setPage = (n: number) => {
    if (!param) return setLocal(n)
    setParams((p) => {
      if (n <= 1) p.delete(param)
      else p.set(param, String(n))
      return p
    })
  }
  const slice = (items ?? []).slice((page - 1) * size, page * size)
  return { slice, page, pages, total, setPage, from: total ? (page - 1) * size + 1 : 0, to: Math.min(page * size, total) }
}

export function Pager({ page, pages, total, from, to, setPage }: { page: number; pages: number; total: number; from: number; to: number; setPage: (n: number) => void }) {
  if (total === 0) return null
  // Ventana de hasta 5 números alrededor de la página actual.
  const start = Math.max(1, Math.min(page - 2, pages - 4))
  const nums = Array.from({ length: Math.min(5, pages) }, (_, i) => start + i)
  return (
    <nav className="pager" aria-label={t('Paginación')}>
      <span className="muted small">{t('{from}–{to} de {total}', { from, to, total })}</span>
      {pages > 1 && (
        <div className="pager-btns">
          <button type="button" onClick={() => setPage(page - 1)} disabled={page <= 1} aria-label={t('Página anterior')}>
            ‹
          </button>
          {nums.map((n) => (
            <button key={n} type="button" onClick={() => setPage(n)} aria-current={n === page ? 'page' : undefined} aria-label={t('Página {n}', { n })}>
              {n}
            </button>
          ))}
          <button type="button" onClick={() => setPage(page + 1)} disabled={page >= pages} aria-label={t('Página siguiente')}>
            ›
          </button>
        </div>
      )}
    </nav>
  )
}

// ---------- Pestañas (selector para no apilar paneles) ----------

/** Pestañas accesibles (role=tablist) con flechas izquierda/derecha. */
export function Tabs<T extends string>(props: { tabs: { id: T; label: string; badge?: number }[]; value: T; onChange: (v: T) => void; label: string }) {
  return (
    <div className="tabs" role="tablist" aria-label={props.label}>
      {props.tabs.map((tab, i) => (
        <button
          key={tab.id}
          type="button"
          role="tab"
          id={`tab-${tab.id}`}
          aria-selected={props.value === tab.id}
          aria-controls={`panel-${tab.id}`}
          tabIndex={props.value === tab.id ? 0 : -1}
          onClick={() => props.onChange(tab.id)}
          onKeyDown={(e) => {
            const d = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0
            if (!d) return
            const next = props.tabs[(i + d + props.tabs.length) % props.tabs.length]!
            props.onChange(next.id)
            document.getElementById(`tab-${next.id}`)?.focus()
          }}
        >
          {tab.label}
          {tab.badge ? <span className="tab-badge">{tab.badge}</span> : null}
        </button>
      ))}
    </div>
  )
}
