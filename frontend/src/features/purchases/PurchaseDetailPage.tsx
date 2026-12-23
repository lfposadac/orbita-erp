import { useState } from 'react'
import { Link, useParams } from 'react-router'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { date, money, num, pct } from '../../lib/format'
import type { PurchaseOrder } from '../../lib/types'
import { BackLink, ErrorBox, Modal, Skeleton, useToast } from '../../components/ui'
import { t } from '../../i18n'
import { PurchaseStatusBadge } from './status'

export default function PurchaseDetailPage() {
  const { id = '' } = useParams()
  const { can, me } = useAuth()
  const qc = useQueryClient()
  const toast = useToast()
  const [receiving, setReceiving] = useState(false)

  const { data: o, error, isLoading } = useQuery({ queryKey: ['purchases', 'one', id], queryFn: () => api.get<PurchaseOrder>(`/purchases/${id}`) })

  const refresh = () => {
    qc.invalidateQueries({ queryKey: ['purchases'] })
    qc.invalidateQueries({ queryKey: ['products'] })
    qc.invalidateQueries({ queryKey: ['dashboard'] })
  }
  const action = useMutation({
    mutationFn: ({ run }: { run: () => Promise<PurchaseOrder>; ok: string }) => run(),
    onSuccess: (_, v) => {
      refresh()
      toast(v.ok)
    },
    onError: (e) => toast(e.message, 'error'),
  })

  if (isLoading) return <Skeleton />
  if (error || !o) return <ErrorBox error={error} />

  const busy = action.isPending
  const pending = o.lines?.some((l) => l.received_qty < l.qty) ?? false
  const receivable = ['draft', 'sent', 'partial'].includes(o.status) && pending

  return (
    <div className="stack">
      <div className="row no-print">
        <BackLink to="/compras" label={t('Volver a compras')} />
        <span className="spacer" />
        <button className="btn" onClick={() => window.print()}>{t('Imprimir o PDF')}</button>
        {can.write && (
          <>
            {o.status === 'draft' && (
              <>
                <Link className="btn" to={`/compras/${o.id}/editar`}>{t('Editar')}</Link>
                <button className="btn" disabled={busy} onClick={() => action.mutate({ run: () => api.patch(`/purchases/${o.id}/status`, { status: 'sent' }), ok: t('Marcada como enviada') })}>
                  {t('Marcar enviada')}
                </button>
              </>
            )}
            {(o.status === 'draft' || o.status === 'sent') && (
              <button className="btn danger" disabled={busy} onClick={() => confirm(t('¿Anular la orden de compra?')) && action.mutate({ run: () => api.post(`/purchases/${o.id}/cancel`), ok: t('Orden anulada') })}>
                {t('Anular')}
              </button>
            )}
            {receivable && (
              <button className="btn primary" disabled={busy} onClick={() => setReceiving(true)}>{t('Recibir mercancía')}</button>
            )}
          </>
        )}
      </div>

      <article className="doc-sheet">
        <div className="doc-top">
          <div>
            <div className="muted">{t('Orden de compra')}</div>
            <div className="doc-number">{o.number}</div>
            <div style={{ marginTop: 6 }}><PurchaseStatusBadge status={o.status} /></div>
          </div>
          <div className="right">
            <strong>{me?.company}</strong>
            <div className="small muted">{t('Emitida el {date}', { date: date(o.issue_date) })}</div>
            {o.expected_date && <div className="small muted">{t('Entrega')} {date(o.expected_date)}</div>}
          </div>
        </div>
        <div style={{ marginBottom: 20 }}>
          <div className="muted small">{t('Proveedor')}</div>
          <Link to={`/contactos/${o.supplier_id}`} className="cell-main">{o.supplier_name}</Link>
        </div>

        <table>
          <thead>
            <tr>
              <th>{t('Descripción')}</th>
              <th className="num">{t('Cant.')}</th>
              <th className="num no-print">{t('Recibido')}</th>
              <th className="num">{t('Costo')}</th>
              <th className="num">{t('IVA')}</th>
              <th className="num">{t('Subtotal')}</th>
            </tr>
          </thead>
          <tbody>
            {o.lines?.map((l) => (
              <tr key={l.id}>
                <td>
                  {l.description}
                  <div className="cell-sub mono">{l.sku}</div>
                </td>
                <td className="num">{num(l.qty)}</td>
                <td className={`num no-print ${l.received_qty >= l.qty ? '' : 'muted'}`}>{num(l.received_qty)}</td>
                <td className="num nowrap">{money(l.unit_cost)}</td>
                <td className="num">{pct(l.tax_rate)}</td>
                <td className="num nowrap">{money(l.line_subtotal)}</td>
              </tr>
            ))}
          </tbody>
        </table>

        <div className="doc-totals">
          <div><span>{t('Subtotal')}</span><span>{money(o.subtotal)}</span></div>
          <div><span>{t('IVA')}</span><span>{money(o.tax_total)}</span></div>
          <div className="grand"><span>{t('Total')}</span><span>{money(o.total)}</span></div>
        </div>
        {o.notes && <p className="small" style={{ marginTop: 20, whiteSpace: 'pre-wrap' }}>{o.notes}</p>}
      </article>

      {receiving && <ReceiveForm order={o} onClose={() => setReceiving(false)} onDone={refresh} />}
    </div>
  )
}

function ReceiveForm(props: { order: PurchaseOrder; onClose: () => void; onDone: () => void }) {
  const toast = useToast()
  const lines = (props.order.lines ?? []).filter((l) => l.received_qty < l.qty)
  const [qty, setQty] = useState<Record<string, number>>(() => Object.fromEntries(lines.map((l) => [l.id, Math.round((l.qty - l.received_qty) * 100) / 100])))
  const save = useMutation({
    mutationFn: () => api.post<PurchaseOrder>(`/purchases/${props.order.id}/receive`, { lines: lines.map((l) => ({ line_id: l.id, qty: qty[l.id] ?? 0 })) }),
    onSuccess: (o) => {
      props.onDone()
      toast(o.status === 'received' ? t('Orden recibida completa; el inventario ya se actualizó') : t('Recepción parcial registrada; el inventario ya se actualizó'))
      props.onClose()
    },
  })
  const any = lines.some((l) => (qty[l.id] ?? 0) > 0)
  return (
    <Modal
      open
      wide
      onClose={props.onClose}
      title={t('Recibir {number}', { number: props.order.number })}
      footer={
        <>
          <button className="btn" onClick={props.onClose}>{t('Cancelar')}</button>
          <button className="btn primary" disabled={save.isPending || !any} onClick={() => save.mutate()}>{t('Registrar recepción')}</button>
        </>
      }
    >
      <ErrorBox error={save.error} />
      <p className="small muted">{t('Escribe lo que llegó. Lo que quede pendiente se puede recibir después.')}</p>
      <table>
        <thead>
          <tr>
            <th>{t('Producto')}</th>
            <th className="num">{t('Pendiente')}</th>
            <th className="num">{t('Llegó')}</th>
          </tr>
        </thead>
        <tbody>
          {lines.map((l) => {
            const pending = Math.round((l.qty - l.received_qty) * 100) / 100
            return (
              <tr key={l.id}>
                <td>{l.description}<div className="cell-sub mono">{l.sku}</div></td>
                <td className="num">{num(pending)}</td>
                <td className="num">
                  <input className="input right" type="number" min={0} max={pending} step="any" value={qty[l.id] ?? 0}
                    onChange={(e) => setQty((q) => ({ ...q, [l.id]: Number(e.target.value) }))} aria-label={t('Cantidad recibida de {product}', { product: l.description })} />
                </td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </Modal>
  )
}
