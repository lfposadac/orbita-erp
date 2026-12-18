import { Component, createContext, use, useCallback, useEffect, useRef, useState, type ErrorInfo, type ReactNode } from 'react'
import { statusLabel } from '../lib/format'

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
            <button className="btn ghost small" onClick={props.onClose} aria-label="Cerrar ventana">
              Cerrar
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
        {items.map((t) => (
          <div key={t.id} className={`toast ${t.kind === 'error' ? 'error' : ''}`}>
            {t.text}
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
      {error instanceof Error ? error.message : 'Algo salió mal.'}
    </div>
  )
}

const statusTone: Record<string, string> = {
  overdue: 'red', paid: 'green', accepted: 'green', delivered: 'green', invoiced: 'brand', converted: 'brand', confirmed: 'brand',
  sent: 'brand', partial: 'pink', issued: 'amber', rejected: 'red', cancelled: 'red', void: 'red',
}

export function StatusBadge({ status, overdue }: { status: string; overdue?: boolean }) {
  if (overdue) return <span className="badge red">Vencida</span>
  return <span className={`badge ${statusTone[status] ?? ''}`}>{statusLabel[status] ?? status}</span>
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
export function Skeleton({ rows = 5, label = 'Cargando…' }: { rows?: number; label?: string }) {
  return (
    <div className="panel-body stack" style={{ gap: 12 }} role="status" aria-live="polite">
      <span className="sr-only" style={{ position: 'absolute', width: 1, height: 1, overflow: 'hidden', clip: 'rect(0 0 0 0)' }}>
        {label}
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
        <h2>Esta pantalla tuvo un problema</h2>
        <p className="muted">El resto de la aplicación sigue funcionando. Reintenta, o vuelve al inicio si el problema continúa.</p>
        <div className="row">
          <button className="btn primary" onClick={() => this.setState({ failed: false })}>
            Reintentar
          </button>
          <a className="btn" href={import.meta.env.BASE_URL}>
            Ir al inicio
          </a>
        </div>
      </div>
    )
  }
}
