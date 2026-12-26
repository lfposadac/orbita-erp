import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { date, docKindLabel, money, num, pct, today } from '../../lib/format'
import type { SalesDocument } from '../../lib/types'
import { BackLink, ErrorBox, Field, Modal, StatusBadge, useToast, Skeleton } from '../../components/ui'
import { t } from '../../i18n'
import { EInvoiceBlock, EmitEInvoiceButton } from '../einvoicing/EInvoiceSection'

const methodLabel = (): Record<string, string> => ({ transfer: t('Transferencia'), cash: t('Efectivo'), card: t('Tarjeta'), other: t('Otro') })
const backLabel = (kind: string) =>
  kind === 'invoice' ? t('Volver a facturas') : kind === 'order' ? t('Volver a pedidos') : kind === 'credit_note' ? t('Volver a notas crédito') : t('Volver a cotizaciones')

export default function DocumentDetailPage() {
  const { id = '' } = useParams()
  const { can, me } = useAuth()
  const nav = useNavigate()
  const qc = useQueryClient()
  const toast = useToast()
  const [paying, setPaying] = useState(false)
  const [crediting, setCrediting] = useState(false)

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

  if (isLoading) return <Skeleton />
  if (error || !d) return <ErrorBox error={error} />

  const run = (path: string, ok: string, body?: unknown) => action.mutate({ path, ok, body })
  const busy = action.isPending
  const editable = d.kind === 'quote' && (d.status === 'draft' || d.status === 'sent')

  return (
    <div className="stack">
      <div className="row no-print">
        <BackLink to={`/ventas?kind=${d.kind}`} label={backLabel(d.kind)} />
        <span className="spacer" />
        <button className="btn" onClick={() => window.print()}>
          {t('Imprimir o PDF')}
        </button>
        {can.write && (
          <>
            {editable && (
              <Link className="btn" to={`/ventas/${d.id}/editar`}>
                {t('Editar')}
              </Link>
            )}
            {d.kind === 'quote' && d.status === 'draft' && (
              <button className="btn" disabled={busy} onClick={() => run('status', t('Marcada como enviada'), { status: 'sent' })}>
                {t('Marcar enviada')}
              </button>
            )}
            {d.kind === 'quote' && (d.status === 'draft' || d.status === 'sent') && (
              <button className="btn danger" disabled={busy} onClick={() => run('status', t('Cotización rechazada'), { status: 'rejected' })}>
                {t('Marcar rechazada')}
              </button>
            )}
            {d.kind === 'quote' && ['draft', 'sent', 'accepted'].includes(d.status) && (
              <button className="btn primary" disabled={busy} onClick={() => run('convert', t('Pedido creado; el inventario ya se descontó'))}>
                {t('Convertir en pedido')}
              </button>
            )}
            {d.kind === 'order' && d.status === 'confirmed' && (
              <button className="btn" disabled={busy} onClick={() => run('status', t('Pedido entregado'), { status: 'delivered' })}>
                {t('Marcar entregado')}
              </button>
            )}
            {d.kind === 'order' && ['confirmed', 'delivered'].includes(d.status) && (
              <>
                <button className="btn danger" disabled={busy} onClick={() => confirm(t('¿Anular el pedido? El inventario se devuelve.')) && run('cancel', t('Pedido anulado'))}>
                  {t('Anular pedido')}
                </button>
                <button className="btn primary" disabled={busy} onClick={() => run('convert', t('Factura emitida'), { due_days: 30 })}>
                  {t('Facturar')}
                </button>
              </>
            )}
            <EmitEInvoiceButton doc={d} />
            {d.kind === 'invoice' && d.status === 'issued' && !d.einvoice && (
              <button className="btn danger" disabled={busy} onClick={() => confirm(t('¿Anular la factura? El pedido vuelve a quedar por facturar.')) && run('cancel', t('Factura anulada'))}>
                {t('Anular factura')}
              </button>
            )}
            {d.kind === 'invoice' && ['issued', 'partial', 'paid'].includes(d.status) && (
              <button className="btn" onClick={() => setCrediting(true)}>
                {t('Nota crédito')}
              </button>
            )}
            {d.kind === 'invoice' && ['issued', 'partial'].includes(d.status) && (
              <button className="btn primary" onClick={() => setPaying(true)}>
                {t('Registrar pago')}
              </button>
            )}
          </>
        )}
      </div>

      {d.related && d.related.length > 0 && (
        <div className="timeline no-print">
          <span className="muted">{t('Relacionado:')}</span>
          {d.related.map((r) => (
            <Link key={r.id} to={`/ventas/${r.id}`} className="badge brand mono">
              {docKindLabel(r.kind)} {r.number}
            </Link>
          ))}
        </div>
      )}

      <article className="doc-sheet">
        <div className="doc-top">
          <div>
            <div className="muted">{docKindLabel(d.kind)}</div>
            <div className="doc-number">{d.number}</div>
            <div style={{ marginTop: 6 }}>
              <StatusBadge status={d.status} overdue={d.overdue} kind={d.kind} />
            </div>
          </div>
          <div className="right">
            <strong>{me?.company}</strong>
            <div className="small muted">{t('Emitida el {date}', { date: date(d.issue_date) })}</div>
            {d.due_date && (
              <div className="small muted">
                {d.kind === 'invoice' ? t('Vence') : d.kind === 'quote' ? t('Válida hasta') : t('Entrega')} {date(d.due_date)}
              </div>
            )}
            <div className="small muted">{t('Vendedor: {name}', { name: d.owner_name })}</div>
          </div>
        </div>
        <div style={{ marginBottom: 20 }}>
          <div className="muted small">{t('Cliente')}</div>
          <Link to={`/contactos/${d.contact_id}`} className="cell-main">
            {d.contact_name}
          </Link>
          {d.contact_tax_id && <div className="small">{t('NIT')} {d.contact_tax_id}</div>}
        </div>

        <table>
          <thead>
            <tr>
              <th>{t('Descripción')}</th>
              <th className="num">{t('Cant.')}</th>
              <th className="num">{t('Precio')}</th>
              <th className="num">{t('Desc.')}</th>
              <th className="num">{t('IVA')}</th>
              <th className="num">{t('Subtotal')}</th>
            </tr>
          </thead>
          <tbody>
            {d.lines?.map((l) => (
              <tr key={l.id}>
                <td>
                  {l.description}
                  {l.sku && <div className="cell-sub mono">{l.sku}</div>}
                </td>
                <td className="num">{num(l.qty)}</td>
                <td className="num nowrap">{money(l.unit_price)}</td>
                <td className="num">{l.discount_pct ? pct(l.discount_pct) : '—'}</td>
                <td className="num">{pct(l.tax_rate)}</td>
                <td className="num nowrap">{money(l.subtotal)}</td>
              </tr>
            ))}
          </tbody>
        </table>

        <div className="doc-totals">
          <div><span>{t('Subtotal')}</span><span>{money(d.subtotal)}</span></div>
          <div><span>{t('IVA')}</span><span>{money(d.tax_total)}</span></div>
          <div className="grand"><span>{t('Total')}</span><span>{money(d.total)}</span></div>
          {d.kind === 'invoice' && (d.paid_total > 0 || d.credited_total > 0) && (
            <>
              {d.paid_total > 0 && <div className="muted"><span>{t('Pagado')}</span><span>{money(d.paid_total)}</span></div>}
              {d.credited_total > 0 && <div className="muted"><span>{t('Notas crédito')}</span><span>{money(d.credited_total)}</span></div>}
              {d.balance < 0 ? (
                <div><strong>{t('Saldo a favor del cliente')}</strong><strong>{money(-d.balance)}</strong></div>
              ) : (
                <div><strong>{t('Saldo')}</strong><strong>{money(d.balance)}</strong></div>
              )}
            </>
          )}
        </div>
        {d.notes && (
          <p className="small" style={{ marginTop: 20, whiteSpace: 'pre-wrap' }}>
            {d.kind === 'credit_note' && <strong>{t('Motivo:')} </strong>}
            {d.notes}
          </p>
        )}
        <EInvoiceBlock doc={d} />
      </article>

      {d.kind === 'invoice' && d.payments && d.payments.length > 0 && (
        <section className="panel no-print">
          <div className="panel-head"><h2>{t('Pagos recibidos')}</h2></div>
          <ul className="panel-list">
            {d.payments.map((p) => (
              <li key={p.id}>
                <span>
                  {date(p.paid_at)}, {methodLabel()[p.method] ?? p.method}
                  {p.reference && <span className="muted"> ({t('ref.')} {p.reference})</span>}
                </span>
                <strong>{money(p.amount)}</strong>
              </li>
            ))}
          </ul>
        </section>
      )}

      {paying && <PaymentForm doc={d} onClose={() => setPaying(false)} onDone={refresh} />}
      {crediting && <CreditNoteForm doc={d} onClose={() => setCrediting(false)} onDone={refresh} />}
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
      toast(d.status === 'paid' ? t('Factura pagada por completo') : t('Pago registrado. Saldo: {balance}', { balance: money(d.balance) }))
      props.onClose()
    },
  })
  return (
    <Modal
      open
      onClose={props.onClose}
      title={t('Pago de {number}', { number: props.doc.number })}
      footer={
        <>
          <button className="btn" onClick={props.onClose}>{t('Cancelar')}</button>
          <button className="btn primary" disabled={save.isPending || amount <= 0} onClick={() => save.mutate()}>{t('Registrar pago')}</button>
        </>
      }
    >
      <div className="form-grid">
        <div className="full"><ErrorBox error={save.error} /></div>
        <Field label={t('Monto')} hint={t('Saldo pendiente: {balance}', { balance: money(props.doc.balance) })}>
          <input className="input" type="number" min={0} step="any" max={props.doc.balance} value={amount} onChange={(e) => setAmount(Number(e.target.value))} />
        </Field>
        <Field label={t('Fecha')}>
          <input className="input" type="date" value={paidAt} onChange={(e) => setPaidAt(e.target.value)} />
        </Field>
        <Field label={t('Método')}>
          <select className="input" value={method} onChange={(e) => setMethod(e.target.value)}>
            {Object.entries(methodLabel()).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
          </select>
        </Field>
        <Field label={t('Referencia')}>
          <input className="input" value={reference} onChange={(e) => setReference(e.target.value)} placeholder={t('N.º de transacción')} />
        </Field>
      </div>
    </Modal>
  )
}

// CreditNoteForm acredita cantidades de las líneas de la factura. Los precios,
// descuentos e IVA salen de la factura y los totales los calcula Órbita.
function CreditNoteForm(props: { doc: SalesDocument; onClose: () => void; onDone: () => void }) {
  const toast = useToast()
  const nav = useNavigate()
  const lines = (props.doc.lines ?? []).map((l) => ({ ...l, left: Math.max(0, l.qty - (l.credited_qty ?? 0)) }))
  const [qty, setQty] = useState<Record<string, number>>({})
  const [reason, setReason] = useState('')
  const [restock, setRestock] = useState(true)
  const chosen = lines.filter((l) => (qty[l.id] ?? 0) > 0).map((l) => ({ line_id: l.id, qty: qty[l.id]! }))
  const save = useMutation({
    mutationFn: () => api.post<SalesDocument>(`/documents/${props.doc.id}/credit-notes`, { reason, restock, lines: chosen }),
    onSuccess: (nc) => {
      props.onDone()
      toast(t('Nota crédito {number} emitida', { number: nc.number }))
      props.onClose()
      nav(`/ventas/${nc.id}`)
    },
  })
  return (
    <Modal
      open
      onClose={props.onClose}
      title={t('Nota crédito sobre {number}', { number: props.doc.number })}
      footer={
        <>
          <button className="btn" onClick={props.onClose}>{t('Cancelar')}</button>
          <button className="btn primary" disabled={save.isPending || chosen.length === 0 || reason.trim().length < 5} onClick={() => save.mutate()}>
            {t('Emitir nota crédito')}
          </button>
        </>
      }
    >
      <div className="stack">
        <ErrorBox error={save.error} />
        <table>
          <thead>
            <tr>
              <th>{t('Descripción')}</th>
              <th className="num">{t('Facturado')}</th>
              <th className="num">{t('Disponible')}</th>
              <th className="num">{t('A acreditar')}</th>
            </tr>
          </thead>
          <tbody>
            {lines.map((l) => (
              <tr key={l.id}>
                <td>
                  {l.description}
                  <div className="cell-sub">{money(l.unit_price)}</div>
                </td>
                <td className="num">{num(l.qty)}</td>
                <td className="num">{num(l.left)}</td>
                <td className="num">
                  <input className="input num" type="number" min={0} max={l.left} step="any" disabled={l.left <= 0}
                    aria-label={t('Cantidad a acreditar de {item}', { item: l.description })}
                    value={qty[l.id] ?? ''} onChange={(e) => setQty({ ...qty, [l.id]: Number(e.target.value) })} style={{ maxWidth: 110 }} />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        <Field label={t('Motivo')} hint={t('Queda escrito en la nota: devolución, descuento posterior, error en la factura…')}>
          <textarea className="input" value={reason} maxLength={500} onChange={(e) => setReason(e.target.value)} />
        </Field>
        <label className="check">
          <input type="checkbox" checked={restock} onChange={(e) => setRestock(e.target.checked)} />
          <span>{t('Devolver la mercancía al inventario')}</span>
        </label>
        <p className="small muted">{t('Precios, descuentos e IVA salen de la factura; el total lo calcula Órbita al emitir.')}</p>
      </div>
    </Modal>
  )
}
