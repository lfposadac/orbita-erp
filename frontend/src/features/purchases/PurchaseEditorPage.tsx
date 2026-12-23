import { useMemo, useState, type FormEvent } from 'react'
import { useNavigate, useParams } from 'react-router'
import { useMutation, useQueries, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../lib/api'
import { money } from '../../lib/format'
import type { Contact, Product, PurchaseOrder } from '../../lib/types'
import { PageHead } from '../../components/Layout'
import { BackLink, ErrorBox, Field, Skeleton, useToast } from '../../components/ui'
import { t } from '../../i18n'

interface LineDraft {
  key: number
  product_id: string
  description: string
  qty: number
  unit_cost: number
  tax_rate: number
}

let seq = 0
const blank = (): LineDraft => ({ key: ++seq, product_id: '', description: '', qty: 1, unit_cost: 0, tax_rate: 0 })

/** Mismo redondeo que PostgreSQL. La API recalcula y es la fuente de verdad. */
const round = (n: number) => Math.round(n * 100) / 100
function lineTotals(l: LineDraft) {
  const sub = round(l.qty * l.unit_cost)
  return { sub, tax: round((sub * l.tax_rate) / 100) }
}

export default function PurchaseEditorPage() {
  const { id } = useParams()
  const existing = useQuery({ queryKey: ['purchases', 'one', id], queryFn: () => api.get<PurchaseOrder>(`/purchases/${id}`), enabled: !!id })
  if (id && existing.isLoading) return <div className="panel"><Skeleton /></div>
  if (id && existing.error) return <ErrorBox error={existing.error} />
  return <Editor key={id ?? 'new'} order={existing.data} />
}

function Editor({ order }: { order?: PurchaseOrder }) {
  const nav = useNavigate()
  const qc = useQueryClient()
  const toast = useToast()
  const [supplierId, setSupplierId] = useState(order?.supplier_id ?? '')
  const [expected, setExpected] = useState(order?.expected_date ?? '')
  const [notes, setNotes] = useState(order?.notes ?? '')
  const [lines, setLines] = useState<LineDraft[]>(() =>
    order?.lines?.length
      ? order.lines.map((l) => ({ key: ++seq, product_id: l.product_id, description: l.description, qty: l.qty, unit_cost: l.unit_cost, tax_rate: l.tax_rate }))
      : [blank()],
  )

  const [contacts, products] = useQueries({
    queries: [
      { queryKey: ['contacts', 'all-min'], queryFn: () => api.get<Contact[]>('/contacts?limit=200') },
      { queryKey: ['products', 'active'], queryFn: () => api.get<Product[]>('/products?limit=200') },
    ],
  })
  const productById = useMemo(() => new Map(products.data?.map((p) => [p.id, p]) ?? []), [products.data])
  const totals = lines.reduce((acc, l) => {
    const lt = lineTotals(l)
    return { sub: acc.sub + lt.sub, tax: acc.tax + lt.tax }
  }, { sub: 0, tax: 0 })

  const update = (key: number, patch: Partial<LineDraft>) => setLines((ls) => ls.map((l) => (l.key === key ? { ...l, ...patch } : l)))
  const pickProduct = (key: number, pid: string) => {
    const p = productById.get(pid)
    update(key, p ? { product_id: pid, description: p.name, unit_cost: p.cost, tax_rate: p.tax_rate } : { product_id: '' })
  }

  const save = useMutation({
    mutationFn: () => {
      const body = {
        supplier_id: supplierId,
        expected_date: expected || null,
        notes,
        lines: lines.map((l) => ({ product_id: l.product_id, description: l.description, qty: l.qty, unit_cost: l.unit_cost, tax_rate: l.tax_rate })),
      }
      return order ? api.put<PurchaseOrder>(`/purchases/${order.id}`, body) : api.post<PurchaseOrder>('/purchases', body)
    },
    onSuccess: (o) => {
      qc.invalidateQueries({ queryKey: ['purchases'] })
      toast(t('{number} guardada', { number: o.number }))
      nav(`/compras/${o.id}`, { replace: true })
    },
  })

  function submit(e: FormEvent) {
    e.preventDefault()
    save.mutate()
  }

  const ready = supplierId && lines.every((l) => l.product_id && l.qty > 0)

  return (
    <form onSubmit={submit}>
      <BackLink to={order ? `/compras/${order.id}` : '/compras'} label={order ? t('Volver a la orden') : t('Volver a compras')} />
      <PageHead title={order ? t('Editar {number}', { number: order.number }) : t('Nueva orden de compra')} subtitle={t('Una orden no mueve inventario hasta que recibes la mercancía.')}>
        <button type="button" className="btn" onClick={() => nav(-1)}>{t('Cancelar')}</button>
        <button className="btn primary" disabled={save.isPending || !ready}>{save.isPending ? t('Guardando…') : t('Guardar')}</button>
      </PageHead>
      <div className="stack">
        <ErrorBox error={save.error} />
        <section className="panel panel-body form-grid">
          <Field label={t('Proveedor')}>
            <select className="input" required value={supplierId} onChange={(e) => setSupplierId(e.target.value)}>
              <option value="">{t('Elige un proveedor')}</option>
              {contacts.data?.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
            </select>
          </Field>
          <Field label={t('Fecha de entrega esperada')}>
            <input className="input" type="date" value={expected} onChange={(e) => setExpected(e.target.value)} />
          </Field>
        </section>

        <section className="table-wrap">
          <table className="lines-editor">
            <thead>
              <tr>
                <th style={{ width: '40%' }}>{t('Producto')}</th>
                <th className="num">{t('Cant.')}</th>
                <th className="num">{t('Costo unitario')}</th>
                <th className="num">{t('IVA %')}</th>
                <th className="num">{t('Subtotal')}</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {lines.map((l, i) => {
                const p = productById.get(l.product_id)
                return (
                  <tr key={l.key}>
                    <td>
                      <select className="input" required value={l.product_id} onChange={(e) => pickProduct(l.key, e.target.value)} aria-label={t('Producto línea {n}', { n: i + 1 })}>
                        <option value="">{t('Elige un producto')}</option>
                        {products.data?.filter((x) => x.active).map((x) => (
                          <option key={x.id} value={x.id}>{x.sku}: {x.name}</option>
                        ))}
                      </select>
                      <input className="input" style={{ marginTop: 6 }} placeholder={t('Descripción')} value={l.description} onChange={(e) => update(l.key, { description: e.target.value })} aria-label={t('Descripción línea {n}', { n: i + 1 })} />
                      {p?.track_stock && <div className="small muted" style={{ marginTop: 4 }}>{t('En inventario: {stock}', { stock: p.stock })}</div>}
                    </td>
                    <td><input className="input right" type="number" min={0.01} step="any" value={l.qty} onChange={(e) => update(l.key, { qty: Number(e.target.value) })} aria-label={t('Cantidad')} /></td>
                    <td><input className="input right" type="number" min={0} step="any" value={l.unit_cost} onChange={(e) => update(l.key, { unit_cost: Number(e.target.value) })} aria-label={t('Costo unitario')} /></td>
                    <td><input className="input right" type="number" min={0} max={100} step="any" value={l.tax_rate} onChange={(e) => update(l.key, { tax_rate: Number(e.target.value) })} aria-label={t('IVA')} /></td>
                    <td className="num nowrap">{money(lineTotals(l).sub)}</td>
                    <td>
                      <button type="button" className="btn ghost small" disabled={lines.length === 1} onClick={() => setLines((ls) => ls.filter((x) => x.key !== l.key))} aria-label={t('Quitar línea {n}', { n: i + 1 })}>
                        {t('Quitar')}
                      </button>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
          <div className="panel-body row" style={{ justifyContent: 'space-between', alignItems: 'flex-start' }}>
            <button type="button" className="btn" onClick={() => setLines((ls) => [...ls, blank()])}>{t('Agregar línea')}</button>
            <div className="doc-totals" style={{ marginTop: 0 }}>
              <div><span>{t('Subtotal')}</span><span>{money(totals.sub)}</span></div>
              <div><span>{t('IVA')}</span><span>{money(totals.tax)}</span></div>
              <div className="grand"><span>{t('Total')}</span><span>{money(totals.sub + totals.tax)}</span></div>
            </div>
          </div>
        </section>

        <Field label={t('Notas para el proveedor')}>
          <textarea className="input" value={notes} onChange={(e) => setNotes(e.target.value)} placeholder={t('Condiciones, lugar de entrega…')} />
        </Field>
      </div>
    </form>
  )
}
