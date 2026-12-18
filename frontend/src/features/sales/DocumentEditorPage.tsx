import { useMemo, useState, type FormEvent } from 'react'
import { useNavigate, useParams, useSearchParams } from 'react-router'
import { useMutation, useQueries, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { money } from '../../lib/format'
import type { Contact, Product, SalesDocument } from '../../lib/types'
import { PageHead } from '../../components/Layout'
import { BackLink, ErrorBox, Field, Segmented, useToast, Skeleton } from '../../components/ui'
import { t } from '../../i18n'

interface LineDraft {
  key: number
  product_id: string
  description: string
  qty: number
  unit_price: number
  discount_pct: number
  tax_rate: number
}

let seq = 0
const blank = (tax: number): LineDraft => ({ key: ++seq, product_id: '', description: '', qty: 1, unit_price: 0, discount_pct: 0, tax_rate: tax })

/** Mismo redondeo que PostgreSQL: 2 decimales por línea. La API recalcula y es la fuente de verdad. */
const round = (n: number) => Math.round(n * 100) / 100
function lineTotals(l: LineDraft) {
  const sub = round(l.qty * l.unit_price * (1 - l.discount_pct / 100))
  const tax = round((sub * l.tax_rate) / 100)
  return { sub, tax }
}

export default function DocumentEditorPage() {
  const { id } = useParams()
  const existing = useQuery({ queryKey: ['documents', 'one', id], queryFn: () => api.get<SalesDocument>(`/documents/${id}`), enabled: !!id })
  if (id && existing.isLoading) return <div className="panel"><Skeleton /></div>
  if (id && existing.error) return <ErrorBox error={existing.error} />
  return <Editor key={id ?? 'new'} doc={existing.data} />
}

function Editor({ doc }: { doc?: SalesDocument }) {
  const { me } = useAuth()
  const nav = useNavigate()
  const qc = useQueryClient()
  const toast = useToast()
  const [params] = useSearchParams()
  const tax = me?.tax_rate ?? 19

  const [kind, setKind] = useState<'quote' | 'order'>('quote')
  const [contactId, setContactId] = useState(doc?.contact_id ?? params.get('contact') ?? '')
  const [dueDate, setDueDate] = useState(doc?.due_date ?? '')
  const [notes, setNotes] = useState(doc?.notes ?? '')
  const [lines, setLines] = useState<LineDraft[]>(() =>
    doc?.lines?.length
      ? doc.lines.map((l) => ({ key: ++seq, product_id: l.product_id ?? '', description: l.description, qty: l.qty, unit_price: l.unit_price, discount_pct: l.discount_pct, tax_rate: l.tax_rate }))
      : [blank(tax)],
  )

  const [contacts, products] = useQueries({
    queries: [
      { queryKey: ['contacts', 'all-min'], queryFn: () => api.get<Contact[]>('/contacts?limit=200') },
      { queryKey: ['products', 'active'], queryFn: () => api.get<Product[]>('/products?limit=200') },
    ],
  })
  const productById = useMemo(() => new Map(products.data?.map((p) => [p.id, p]) ?? []), [products.data])

  const totals = lines.reduce(
    (acc, l) => {
      const lt = lineTotals(l)
      return { sub: acc.sub + lt.sub, tax: acc.tax + lt.tax }
    },
    { sub: 0, tax: 0 },
  )

  const update = (key: number, patch: Partial<LineDraft>) => setLines((ls) => ls.map((l) => (l.key === key ? { ...l, ...patch } : l)))
  const pickProduct = (key: number, pid: string) => {
    const p = productById.get(pid)
    update(key, p ? { product_id: pid, description: p.name, unit_price: p.unit_price, tax_rate: p.tax_rate } : { product_id: '' })
  }

  const save = useMutation({
    mutationFn: () => {
      const body = {
        kind,
        contact_id: contactId,
        due_date: dueDate,
        notes,
        lines: lines.map((l) => ({
          product_id: l.product_id || null,
          description: l.description,
          qty: l.qty,
          unit_price: l.unit_price,
          discount_pct: l.discount_pct,
          tax_rate: l.tax_rate,
        })),
      }
      return doc ? api.put<SalesDocument>(`/documents/${doc.id}`, body) : api.post<SalesDocument>('/documents', body)
    },
    onSuccess: (d) => {
      qc.invalidateQueries({ queryKey: ['documents'] })
      qc.invalidateQueries({ queryKey: ['products'] })
      qc.invalidateQueries({ queryKey: ['dashboard'] })
      toast(t('{number} guardado', { number: d.number }))
      nav(`/ventas/${d.id}`, { replace: true })
    },
  })

  function submit(e: FormEvent) {
    e.preventDefault()
    save.mutate()
  }

  return (
    <form onSubmit={submit}>
      <BackLink to={doc ? `/ventas/${doc.id}` : '/ventas'} label={doc ? t('Volver al documento') : t('Volver a ventas')} />
      <PageHead title={doc ? t('Editar {number}', { number: doc.number }) : kind === 'quote' ? t('Nueva cotización') : t('Nuevo pedido')} subtitle={kind === 'order' ? t('Un pedido descuenta inventario al guardarse.') : t('Una cotización no mueve inventario.')}>
        <button type="button" className="btn" onClick={() => nav(-1)}>
          {t('Cancelar')}
        </button>
        <button className="btn primary" disabled={save.isPending || !contactId}>
          {save.isPending ? t('Guardando…') : kind === 'order' && !doc ? t('Confirmar pedido') : t('Guardar')}
        </button>
      </PageHead>
      <div className="stack">
        <ErrorBox error={save.error} />
        <section className="panel panel-body form-grid">
          {!doc && (
            <div className="field full">
              <span>{t('Tipo de documento')}</span>
              <div>
              <Segmented
                label={t('Tipo de documento')}
                value={kind}
                onChange={setKind}
                options={[
                  { value: 'quote', label: t('Cotización') },
                  { value: 'order', label: t('Pedido directo') },
                ]}
              />
              </div>
            </div>
          )}
          <Field label={t('Cliente')}>
            <select className="input" required value={contactId} onChange={(e) => setContactId(e.target.value)}>
              <option value="">{t('Elige un cliente')}</option>
              {contacts.data?.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
          </Field>
          <Field label={kind === 'quote' ? t('Válida hasta') : t('Fecha de entrega')}>
            <input className="input" type="date" value={dueDate} onChange={(e) => setDueDate(e.target.value)} />
          </Field>
        </section>

        <section className="table-wrap">
          <table className="lines-editor">
            <thead>
              <tr>
                <th style={{ width: '34%' }}>{t('Producto o descripción')}</th>
                <th className="num">{t('Cant.')}</th>
                <th className="num">{t('Precio')}</th>
                <th className="num">{t('Desc. %')}</th>
                <th className="num">{t('IVA %')}</th>
                <th className="num">{t('Subtotal')}</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {lines.map((l, i) => {
                const p = productById.get(l.product_id)
                const short = p?.track_stock && kind === 'order' && l.qty > p.stock
                return (
                  <tr key={l.key}>
                    <td>
                      <select className="input" value={l.product_id} onChange={(e) => pickProduct(l.key, e.target.value)} aria-label={t('Producto línea {n}', { n: i + 1 })}>
                        <option value="">{t('Línea libre (sin producto)')}</option>
                        {products.data
                          ?.filter((x) => x.active)
                          .map((x) => (
                            <option key={x.id} value={x.id}>
                              {x.sku}: {x.name}
                            </option>
                          ))}
                      </select>
                      <input className="input" style={{ marginTop: 6 }} placeholder={t('Descripción')} required value={l.description} onChange={(e) => update(l.key, { description: e.target.value })} aria-label={t('Descripción línea {n}', { n: i + 1 })} />
                      {p?.track_stock && (
                        <div className={`small ${short ? 'delta-down' : 'muted'}`} style={{ marginTop: 4 }}>
                          {t('Disponible: {stock}', { stock: p.stock })}
                        </div>
                      )}
                    </td>
                    <td><input className="input right" type="number" min={0.01} step="any" value={l.qty} onChange={(e) => update(l.key, { qty: Number(e.target.value) })} aria-label={t('Cantidad')} /></td>
                    <td><input className="input right" type="number" min={0} step="any" value={l.unit_price} onChange={(e) => update(l.key, { unit_price: Number(e.target.value) })} aria-label={t('Precio')} /></td>
                    <td><input className="input right" type="number" min={0} max={100} step="any" value={l.discount_pct} onChange={(e) => update(l.key, { discount_pct: Number(e.target.value) })} aria-label={t('Descuento')} /></td>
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
            <button type="button" className="btn" onClick={() => setLines((ls) => [...ls, blank(tax)])}>
              {t('Agregar línea')}
            </button>
            <div className="doc-totals" style={{ marginTop: 0 }}>
              <div><span>{t('Subtotal')}</span><span>{money(totals.sub)}</span></div>
              <div><span>{t('IVA')}</span><span>{money(totals.tax)}</span></div>
              <div className="grand"><span>{t('Total')}</span><span>{money(totals.sub + totals.tax)}</span></div>
            </div>
          </div>
        </section>

        <Field label={t('Notas para el cliente')}>
          <textarea className="input" value={notes} onChange={(e) => setNotes(e.target.value)} placeholder={t('Condiciones de pago, tiempos de entrega…')} />
        </Field>
      </div>
    </form>
  )
}
