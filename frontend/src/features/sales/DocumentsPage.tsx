import { useDeferredValue } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { useQuery } from '@tanstack/react-query'
import { api, qs } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { date, money } from '../../lib/format'
import type { DocKind, SalesDocument } from '../../lib/types'
import { PageHead } from '../../components/Layout'
import { Empty, ErrorBox, Pager, Segmented, Skeleton, StatusBadge, usePaged } from '../../components/ui'
import { IconPlus } from '../../components/icons'
import { t } from '../../i18n'

const statusOptions = (): Record<string, { value: string; label: string }[]> => ({
  quote: [
    { value: '', label: t('Todas') },
    { value: 'draft', label: t('Borrador') },
    { value: 'sent', label: t('Enviadas') },
    { value: 'accepted', label: t('Aceptadas') },
  ],
  order: [
    { value: '', label: t('Todos') },
    { value: 'confirmed', label: t('Por facturar') },
    { value: 'delivered', label: t('Entregados') },
  ],
  invoice: [
    { value: '', label: t('Todas') },
    { value: 'issued', label: t('Pendientes') },
    { value: 'partial', label: t('Pago parcial') },
    { value: 'overdue', label: t('Vencidas') },
    { value: 'paid', label: t('Pagadas') },
    { value: 'credited', label: t('Acreditadas') },
  ],
  credit_note: [],
  debit_note: [
    { value: '', label: t('Todas') },
    { value: 'issued', label: t('Pendientes') },
    { value: 'overdue', label: t('Vencidas') },
    { value: 'paid', label: t('Pagadas') },
  ],
})

export default function DocumentsPage() {
  const { can } = useAuth()
  const nav = useNavigate()
  const [params, setParams] = useSearchParams()
  const kind = (params.get('kind') as DocKind) || (params.get('status') === 'overdue' ? 'invoice' : 'quote')
  const status = params.get('status') ?? ''
  const q = params.get('q') ?? ''
  const search = useDeferredValue(q.trim())

  const { data, error, isLoading } = useQuery({
    queryKey: ['documents', kind, status, search],
    queryFn: () => api.get<SalesDocument[]>('/documents' + qs({ kind, status, q: search, limit: 200 })),
  })
  const paged = usePaged(data, 10)
  const setFilter = (k: DocKind, s = '') => setParams(s ? { kind: k, status: s } : { kind: k })
  const setQ = (v: string) => setParams((p) => { if (v) p.set('q', v); else p.delete('q'); p.delete('page'); return p }, { replace: true })

  return (
    <>
      <PageHead title={t('Ventas')} subtitle={t('Cotiza, confirma el pedido y factura sin volver a digitar las líneas.')}>
        {can.write && (
          <Link className="btn primary" to="/ventas/nueva">
            <IconPlus width={16} aria-hidden="true" /> {t('Nueva cotización')}
          </Link>
        )}
      </PageHead>
      <div className="toolbar">
        <Segmented
          label={t('Tipo de documento')}
          value={kind}
          onChange={(k) => setFilter(k)}
          options={[
            { value: 'quote', label: t('Cotizaciones') },
            { value: 'order', label: t('Pedidos') },
            { value: 'invoice', label: t('Facturas') },
            { value: 'credit_note', label: t('Notas crédito') },
            { value: 'debit_note', label: t('Notas débito') },
          ]}
        />
        {(statusOptions()[kind] ?? []).length > 0 && (
          <Segmented label={t('Estado')} value={status} onChange={(s) => setFilter(kind, s)} options={statusOptions()[kind] ?? []} />
        )}
        <span className="spacer" />
        <input className="input search" placeholder={t('Número o cliente…')} value={q} onChange={(e) => setQ(e.target.value)} aria-label={t('Buscar documentos')} type="search" autoComplete="off" spellCheck={false} />
      </div>
      <ErrorBox error={error} />
      <div className="table-wrap">
        {isLoading ? (
          <Skeleton />
        ) : !data?.length ? (
          <Empty title={t('No hay documentos con este filtro')} />
        ) : (
          <table>
            <thead>
              <tr>
                <th>{t('Número')}</th>
                <th>{t('Cliente')}</th>
                <th>{t('Fecha')}</th>
                {kind === 'invoice' && <th>{t('Vence')}</th>}
                <th>{t('Estado')}</th>
                <th className="num">{t('Total')}</th>
                {kind === 'invoice' && <th className="num">{t('Saldo')}</th>}
              </tr>
            </thead>
            <tbody>
              {paged.slice.map((d) => (
                <tr key={d.id} className="clickable" onClick={() => nav(`/ventas/${d.id}`)}>
                  <td className="cell-main mono">{d.number}</td>
                  <td>
                    <div>{d.contact_name}</div>
                    <div className="cell-sub">{d.owner_name}</div>
                  </td>
                  <td className="nowrap">{date(d.issue_date)}</td>
                  {kind === 'invoice' && <td className="nowrap">{date(d.due_date)}</td>}
                  <td>
                    <StatusBadge status={d.status} overdue={d.overdue} kind={d.kind} />
                  </td>
                  <td className="num nowrap">{money(d.total)}</td>
                  {kind === 'invoice' && <td className="num nowrap">{d.balance > 0 ? money(d.balance) : <span className="muted">—</span>}</td>}
                </tr>
              ))}
            </tbody>
          </table>
        )}
        <Pager {...paged} />
      </div>
    </>
  )
}
