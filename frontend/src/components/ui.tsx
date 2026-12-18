import { createContext, use, useCallback, useEffect, useRef, useState, type ReactNode } from 'react'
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
            <button className="btn ghost small" onClick={props.onClose} aria-label="Cerrar">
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
  paid: 'green', accepted: 'green', delivered: 'green', invoiced: 'brand', converted: 'brand', confirmed: 'brand',
  sent: 'brand', partial: 'amber', issued: 'amber', rejected: 'red', cancelled: 'red', void: 'red',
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

/** Valor de búsqueda con retardo para no consultar la API en cada tecla. */
export function useDebounced<T>(value: T, ms = 250): T {
  const [v, setV] = useState(value)
  useEffect(() => {
    const t = setTimeout(() => setV(value), ms)
    return () => clearTimeout(t)
  }, [value, ms])
  return v
}
