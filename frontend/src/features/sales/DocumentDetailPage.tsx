import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { date, docKindLabel, money, num, today } from '../../lib/format'
import type { SalesDocument } from '../../lib/types'
import { ErrorBox, Field, Modal, StatusBadge, useToast } from '../../components/ui'

const methodLabel: Record<string, string> = { transfer: 'Transferencia', cash: 'Efectivo', card: 'Tarjeta', other: 'Otro' }

export default function DocumentDetailPage() {
  const { id = '' } = useParams()
  const { can, me } = useAuth()
  const nav = useNavigate()
  const qc = useQueryClient()
  const toast = useToast()
  const [paying, setPaying] = useState(false)

  const { data: d, error, isLoading } = useQuery({ queryKey: ['documents', 'one', id], queryFn: () => api.get<SalesDocument>(`/documents/${id}`) })

  const refresh = () => {
    qc.invalidateQueries({ queryKey: ['documents'] })
    qc.invalidateQueries({ queryKey: ['products'] })
    qc.invalidateQueries({ queryKey: ['dashboard'] })
  }
  const action = useMutation({
    mutationFn: ({ path, body }: { path: string; body?: unknown; ok: string }) => api.post<SalesDocument>(`/documents/${id}/${path}`, body),
    onSuccess: (res, v) => {
      refresh()
      toast(v.ok)
      if (res.id !== id) nav(`/ventas/${res.id}`)
    },
    onError: (e) => toast(e.message, 'error'),
  })

  if (isLoading) return <div className="loading">Cargando…</div>
  if (error || !d) return <ErrorBox error={error} />

  const run = (path: string, ok: string, body?: unknown) => action.mutate({ path, ok, body })
  const busy = action.isPending
  const editable = d.kind === 'quote' && (d.status === 'draft' || d.status === 'sent')

  return (
    <div className="stack">
      <div className="row no-print">
        <Link to={`/ventas?kind=${d.kind}`} className="small">
          Volver a {docKindLabel[d.kind]?.toLowerCase()}s
        </Link>
        <span className="spacer" />
        <button className="btn" onClick={() => window.print()}>
          Imprimir o PDF
        </button>
        {can.write && (
          <>
            {editable && (
              <Link className="btn" to={`/ventas/${d.id}/editar`}>
                Editar
              </Link>
            )}
            {d.kind === 'quote' && d.status === 'draft' && (
              <button className="btn" disabled={busy} onClick={() => run('status', 'Marcada como enviada', { status: 'sent' })}>
                Marcar enviada
              </button>
            )}
            {d.kind === 'quote' && (d.status === 'draft' || d.status === 'sent') && (
              <button className="btn danger" disabled={busy} onClick={() => run('status', 'Cotización rechazada', { status: 'rejected' })}>
                Rechazada
              </button>
            )}
            {d.kind === 'quote' && ['draft', 'sent', 'accepted'].includes(d.status) && (
              <button className="btn primary" disabled={busy} onClick={() => run('convert', 'Pedido creado; el inventario ya se descontó')}>
                Convertir en pedido
              </button>
            )}
            {d.kind === 'order' && d.status === 'confirmed' && (
              <button className="btn" disabled={busy} onClick={() => run('status', 'Pedido entregado', { status: 'delivered' })}>
                Marcar entregado
              </button>
            )}
            {d.kind === 'order' && ['confirmed', 'delivered'].includes(d.status) && (
              <>
                <button className="btn danger" disabled={busy} onClick={() => confirm('¿Anular el pedido? El inventario se devuelve.') && run('cancel', 'Pedido anulado')}>
                  Anular
                </button>
                <button className="btn primary" disabled={busy} onClick={() => run('convert', 'Factura emitida', { due_days: 30 })}>
                  Facturar
                </button>
              </>
            )}
            {d.kind === 'invoice' && d.status === 'issued' && (
              <button className="btn danger" disabled={busy} onClick={() => confirm('¿Anular la factura? El pedido vuelve a quedar por facturar.') && run('cancel', 'Factura anulada')}>
                Anular
              </button>
            )}
            {d.kind === 'invoice' && ['issued', 'partial'].includes(d.status) && (
              <button className="btn primary" onClick={() => setPaying(true)}>
                Registrar pago
              </button>
            )}
          </>
        )}
      </div>

      {d.related && d.related.length > 0 && (
        <div className="timeline no-print">
          <span className="muted">Relacionado:</span>
          {d.related.map((r) => (
            <Link key={r.id} to={`/ventas/${r.id}`} className="badge brand">
              {docKindLabel[r.kind]} {r.number}
            </Link>
          ))}
        </div>
      )}

      <article className="doc-sheet">
        <div className="doc-top">
          <div>
            <div className="muted">{docKindLabel[d.kind]}</div>
            <div className="doc-number">{d.number}</div>
            <div style={{ marginTop: 6 }}>
              <StatusBadge status={d.status} overdue={d.overdue} />
            </div>
          </div>
          <div className="right">
            <strong>{me?.company}</strong>
            <div className="small muted">Emitida el {date(d.issue_date)}</div>
            {d.due_date && (
              <div className="small muted">
                {d.kind === 'invoice' ? 'Vence' : d.kind === 'quote' ? 'Válida hasta' : 'Entrega'} {date(d.due_date)}
              </div>
            )}
            <div className="small muted">Vendedor: {d.owner_name}</div>
          </div>
        </div>
        <div style={{ marginBottom: 20 }}>
          <div className="muted small">Cliente</div>
          <Link to={`/contactos/${d.contact_id}`} className="cell-main">
            {d.contact_name}
          </Link>
          {d.contact_tax_id && <div className="small">NIT {d.contact_tax_id}</div>}
        </div>

        <table>
          <thead>
            <tr>
              <th>Descripción</th>
              <th className="num">Cant.</th>
              <th className="num">Precio</th>
              <th className="num">Desc.</th>
              <th className="num">IVA</th>
              <th className="num">Subtotal</th>
            </tr>
          </thead>
          <tbody>
            {d.lines?.map((l) => (
              <tr key={l.id}>
                <td>
                  {l.description}
                  {l.sku && <div className="cell-sub">{l.sku}</div>}
                </td>
                <td className="num">{num(l.qty)}</td>
                <td className="num nowrap">{money(l.unit_price)}</td>
                <td className="num">{l.discount_pct ? `${num(l.discount_pct)} %` : '—'}</td>
                <td className="num">{num(l.tax_rate)} %</td>
                <td className="num nowrap">{money(l.subtotal)}</td>
              </tr>
            ))}
          </tbody>
        </table>

        <div className="doc-totals">
          <div><span>Subtotal</span><span>{money(d.subtotal)}</span></div>
          <div><span>IVA</span><span>{money(d.tax_total)}</span></div>
          <div className="grand"><span>Total</span><span>{money(d.total)}</span></div>
          {d.kind === 'invoice' && d.paid_total > 0 && (
            <>
              <div className="muted"><span>Pagado</span><span>{money(d.paid_total)}</span></div>
              <div><strong>Saldo</strong><strong>{money(d.balance)}</strong></div>
            </>
          )}
        </div>
        {d.notes && <p className="small" style={{ marginTop: 20, whiteSpace: 'pre-wrap' }}>{d.notes}</p>}
      </article>

      {d.kind === 'invoice' && d.payments && d.payments.length > 0 && (
        <section className="panel no-print">
          <div className="panel-head"><h2>Pagos recibidos</h2></div>
          <ul className="panel-list">
            {d.payments.map((p) => (
              <li key={p.id}>
                <span>
                  {date(p.paid_at)}, {methodLabel[p.method] ?? p.method}
                  {p.reference && <span className="muted"> (ref. {p.reference})</span>}
                </span>
                <strong>{money(p.amount)}</strong>
              </li>
            ))}
          </ul>
        </section>
      )}

      {paying && <PaymentForm doc={d} onClose={() => setPaying(false)} onDone={refresh} />}
    </div>
  )
}

function PaymentForm(props: { doc: SalesDocument; onClose: () => void; onDone: () => void }) {
  const toast = useToast()
  const [amount, setAmount] = useState(props.doc.balance)
  const [method, setMethod] = useState('transfer')
  const [reference, setReference] = useState('')
  const [paidAt, setPaidAt] = useState(today())
  const save = useMutation({
    mutationFn: () => api.post<SalesDocument>(`/documents/${props.doc.id}/payments`, { amount, method, reference, paid_at: paidAt }),
    onSuccess: (d) => {
      props.onDone()
      toast(d.status === 'paid' ? 'Factura pagada por completo' : `Pago registrado. Saldo: ${money(d.balance)}`)
      props.onClose()
    },
  })
  return (
    <Modal
      open
      onClose={props.onClose}
      title={`Pago de ${props.doc.number}`}
      footer={
        <>
          <button className="btn" onClick={props.onClose}>Cancelar</button>
          <button className="btn primary" disabled={save.isPending || amount <= 0} onClick={() => save.mutate()}>Registrar pago</button>
        </>
      }
    >
      <div className="form-grid">
        <div className="full"><ErrorBox error={save.error} /></div>
        <Field label="Monto" hint={`Saldo pendiente: ${money(props.doc.balance)}`}>
          <input className="input" type="number" min={0} step="any" max={props.doc.balance} value={amount} onChange={(e) => setAmount(Number(e.target.value))} />
        </Field>
        <Field label="Fecha">
          <input className="input" type="date" value={paidAt} onChange={(e) => setPaidAt(e.target.value)} />
        </Field>
        <Field label="Método">
          <select className="input" value={method} onChange={(e) => setMethod(e.target.value)}>
            {Object.entries(methodLabel).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
          </select>
        </Field>
        <Field label="Referencia">
          <input className="input" value={reference} onChange={(e) => setReference(e.target.value)} placeholder="N.º de transacción" />
        </Field>
      </div>
    </Modal>
  )
}
