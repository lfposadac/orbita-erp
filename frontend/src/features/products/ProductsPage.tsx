import { useDeferredValue, useState, type FormEvent } from 'react'
import { useSearchParams } from 'react-router'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, qs } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { dateTime, money, num, pct } from '../../lib/format'
import type { Product, StockMovement } from '../../lib/types'
import { PageHead } from '../../components/Layout'
import { Empty, ErrorBox, Field, Modal, Pager, Segmented, Skeleton, usePaged, useToast } from '../../components/ui'
import { IconPlus } from '../../components/icons'
import { t } from '../../i18n'

type Dialog = { type: 'edit'; product?: Product } | { type: 'adjust'; product: Product } | { type: 'kardex'; product: Product } | null

export default function ProductsPage() {
  const { can, me } = useAuth()
  const [params, setParams] = useSearchParams()
  const q = params.get('q') ?? ''
  const low = (params.get('stock') === 'low' ? 'low' : 'all') as 'all' | 'low'
  const setParam = (k: string, v: string) => setParams((p) => { if (v) p.set(k, v); else p.delete(k); p.delete('page'); return p }, { replace: true })
  const [dialog, setDialog] = useState<Dialog>(null)
  const search = useDeferredValue(q.trim())
  const { data, error, isLoading } = useQuery({
    queryKey: ['products', search, low],
    queryFn: () => api.get<Product[]>('/products' + qs({ q: search, low: low === 'low' ? 1 : undefined, limit: 200 })),
  })

  const paged = usePaged(data, 10)

  return (
    <>
      <PageHead title={t('Productos e inventario')} subtitle={t('El stock solo cambia con pedidos o ajustes registrados, así cada unidad tiene historia.')}>
        {can.write && (
          <button className="btn primary" onClick={() => setDialog({ type: 'edit' })}>
            <IconPlus width={16} aria-hidden="true" /> {t('Nuevo producto')}
          </button>
        )}
      </PageHead>
      <div className="toolbar">
        <input className="input search" placeholder={t('Nombre o SKU…')} value={q} onChange={(e) => setParam('q', e.target.value)} aria-label={t('Buscar productos')} type="search" autoComplete="off" spellCheck={false} />
        <Segmented label={t('Filtro de stock')} value={low} onChange={(v) => setParam('stock', v === 'low' ? 'low' : '')} options={[{ value: 'all', label: t('Todos') }, { value: 'low', label: t('Por reponer') }]} />
      </div>
      <ErrorBox error={error} />
      <div className="table-wrap">
        {isLoading ? (
          <Skeleton />
        ) : !data?.length ? (
          <Empty title={low === 'low' ? t('Nada por reponer') : t('Sin productos')}>{low === 'low' ? t('Todo está sobre el stock mínimo.') : t('Crea tu catálogo para empezar a cotizar.')}</Empty>
        ) : (
          <table>
            <thead>
              <tr>
                <th>{t('Producto')}</th>
                <th className="num">{t('Precio')}</th>
                <th className="num">{t('Margen')}</th>
                <th className="num">{t('IVA')}</th>
                <th className="num">{t('Stock')}</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {paged.slice.map((p) => (
                <tr key={p.id} style={{ opacity: p.active ? 1 : 0.55 }}>
                  <td>
                    <div className="cell-main">{p.name}</div>
                    <div className="cell-sub mono">
                      {p.sku}
                      {!p.active && `, ${t('inactivo')}`}
                    </div>
                  </td>
                  <td className="num nowrap">{money(p.unit_price)}</td>
                  <td className="num">{p.unit_price > 0 && p.cost > 0 ? pct(((p.unit_price - p.cost) / p.unit_price) * 100) : '—'}</td>
                  <td className="num">{pct(p.tax_rate)}</td>
                  <td className="num">
                    {p.track_stock ? (
                      <span className={p.low_stock ? 'badge amber' : ''}>
                        {num(p.stock)}
                        {p.low_stock && ` / ${t('mín')} ${num(p.min_stock)}`}
                      </span>
                    ) : (
                      <span className="muted small">{t('Servicio')}</span>
                    )}
                  </td>
                  <td className="right nowrap">
                    {p.track_stock && (
                      <button className="btn ghost small" onClick={() => setDialog({ type: 'kardex', product: p })}>
                        {t('Movimientos')}
                      </button>
                    )}
                    {can.write && p.track_stock && (
                      <button className="btn ghost small" onClick={() => setDialog({ type: 'adjust', product: p })}>
                        {t('Ajustar')}
                      </button>
                    )}
                    {can.write && (
                      <button className="btn small" onClick={() => setDialog({ type: 'edit', product: p })}>
                        {t('Editar')}
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
        <Pager {...paged} />
      </div>
      {dialog?.type === 'edit' && <ProductForm product={dialog.product} defaultTax={me?.tax_rate ?? 19} onClose={() => setDialog(null)} />}
      {dialog?.type === 'adjust' && <AdjustForm product={dialog.product} onClose={() => setDialog(null)} />}
      {dialog?.type === 'kardex' && <Kardex product={dialog.product} onClose={() => setDialog(null)} />}
    </>
  )
}

function ProductForm(props: { product?: Product; defaultTax: number; onClose: () => void }) {
  const qc = useQueryClient()
  const toast = useToast()
  const p = props.product
  const [f, setF] = useState({
    sku: p?.sku ?? '',
    name: p?.name ?? '',
    description: p?.description ?? '',
    unit_price: p?.unit_price ?? 0,
    cost: p?.cost ?? 0,
    tax_rate: p?.tax_rate ?? props.defaultTax,
    track_stock: p?.track_stock ?? true,
    min_stock: p?.min_stock ?? 0,
    initial_stock: 0,
    active: p?.active ?? true,
  })
  const save = useMutation({
    mutationFn: () => (p ? api.put<Product>(`/products/${p.id}`, f) : api.post<Product>('/products', f)),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['products'] })
      toast(p ? t('Producto actualizado') : t('Producto creado'))
      props.onClose()
    },
  })
  const numField = (k: 'unit_price' | 'cost' | 'tax_rate' | 'min_stock' | 'initial_stock') => ({
    type: 'number',
    min: 0,
    step: 'any',
    value: f[k],
    onChange: (e: React.ChangeEvent<HTMLInputElement>) => setF({ ...f, [k]: Number(e.target.value) }),
  })
  function submit(e: FormEvent) {
    e.preventDefault()
    save.mutate()
  }
  return (
    <Modal
      open
      onClose={props.onClose}
      title={p ? t('Editar {sku}', { sku: p.sku }) : t('Nuevo producto')}
      footer={
        <>
          <button className="btn" onClick={props.onClose}>
            {t('Cancelar')}
          </button>
          <button className="btn primary" form="product-form" disabled={save.isPending}>
            {t('Guardar')}
          </button>
        </>
      }
    >
      <form id="product-form" className="form-grid" onSubmit={submit}>
        <div className="full">
          <ErrorBox error={save.error} />
        </div>
        <Field label="SKU">
          <input className="input" required value={f.sku} onChange={(e) => setF({ ...f, sku: e.target.value })} />
        </Field>
        <Field label={t('Nombre')}>
          <input className="input" required value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} />
        </Field>
        <Field label={t('Precio de venta (sin IVA)')}>
          <input className="input" {...numField('unit_price')} />
        </Field>
        <Field label={t('Costo')}>
          <input className="input" {...numField('cost')} />
        </Field>
        <Field label={t('IVA %')}>
          <input className="input" {...numField('tax_rate')} max={100} />
        </Field>
        <Field label={t('Stock mínimo')} hint={t('Por debajo de este valor aparece como por reponer.')}>
          <input className="input" {...numField('min_stock')} disabled={!f.track_stock} />
        </Field>
        {!p && f.track_stock && (
          <Field label={t('Stock inicial')}>
            <input className="input" {...numField('initial_stock')} />
          </Field>
        )}
        <Field label={t('Descripción')} full>
          <textarea className="input" value={f.description} onChange={(e) => setF({ ...f, description: e.target.value })} />
        </Field>
        <label className="check full">
          <input type="checkbox" checked={f.track_stock} onChange={(e) => setF({ ...f, track_stock: e.target.checked })} /> {t('Controla inventario (desmárcalo para servicios)')}
        </label>
        <label className="check full">
          <input type="checkbox" checked={f.active} onChange={(e) => setF({ ...f, active: e.target.checked })} /> {t('Activo para vender')}
        </label>
      </form>
    </Modal>
  )
}

function AdjustForm(props: { product: Product; onClose: () => void }) {
  const qc = useQueryClient()
  const toast = useToast()
  const [qty, setQty] = useState(0)
  const [reason, setReason] = useState('')
  const save = useMutation({
    mutationFn: () => api.post<Product>(`/products/${props.product.id}/adjust`, { qty, reason }),
    onSuccess: (p) => {
      qc.invalidateQueries({ queryKey: ['products'] })
      qc.invalidateQueries({ queryKey: ['dashboard'] })
      toast(t('Stock de {sku}: {stock}', { sku: p.sku, stock: num(p.stock) }))
      props.onClose()
    },
  })
  return (
    <Modal
      open
      onClose={props.onClose}
      title={t('Ajustar stock de {sku}', { sku: props.product.sku })}
      footer={
        <>
          <button className="btn" onClick={props.onClose}>
            {t('Cancelar')}
          </button>
          <button className="btn primary" onClick={() => save.mutate()} disabled={save.isPending || qty === 0}>
            {t('Registrar ajuste')}
          </button>
        </>
      }
    >
      <div className="stack">
        <ErrorBox error={save.error} />
        <p>
          {t('Stock actual:')} <strong>{num(props.product.stock)}</strong>. {t('Después del ajuste:')} <strong>{num(props.product.stock + qty)}</strong>.
        </p>
        <Field label={t('Cantidad')} hint={t('Positiva para entradas (compras, devoluciones), negativa para salidas (merma, daño).')}>
          <input className="input" type="number" step="any" value={qty} onChange={(e) => setQty(Number(e.target.value))} />
        </Field>
        <Field label={t('Motivo')}>
          <input className="input" value={reason} onChange={(e) => setReason(e.target.value)} placeholder={t('Compra a proveedor, conteo físico…')} />
        </Field>
      </div>
    </Modal>
  )
}

function Kardex(props: { product: Product; onClose: () => void }) {
  const { data, error, isLoading } = useQuery({
    queryKey: ['products', 'movements', props.product.id],
    queryFn: () => api.get<StockMovement[]>(`/products/${props.product.id}/movements`),
  })
  const paged = usePaged(data, 8, null)
  return (
    <Modal open onClose={props.onClose} title={t('Movimientos de {sku}', { sku: props.product.sku })} wide>
      <ErrorBox error={error} />
      {isLoading ? (
        <Skeleton rows={4} />
      ) : (
        <table>
          <thead>
            <tr>
              <th>{t('Fecha')}</th>
              <th>{t('Motivo')}</th>
              <th>{t('Usuario')}</th>
              <th className="num">{t('Cantidad')}</th>
            </tr>
          </thead>
          <tbody>
            {paged.slice.map((m) => (
              <tr key={m.id}>
                <td className="nowrap">{dateTime(m.created_at)}</td>
                <td>{m.reason}</td>
                <td className="muted">{m.user}</td>
                <td className={`num ${m.qty < 0 ? 'delta-down' : 'delta-up'}`}>
                  {m.qty > 0 ? '+' : ''}
                  {num(m.qty)}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <Pager {...paged} />
    </Modal>
  )
}
