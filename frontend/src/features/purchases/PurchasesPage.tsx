import { useDeferredValue } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { useQuery } from '@tanstack/react-query'
import { api, qs } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { date, money } from '../../lib/format'
import type { PurchaseOrder, PurchaseStatus } from '../../lib/types'
import { PageHead } from '../../components/Layout'
import { Empty, ErrorBox, Pager, Segmented, Skeleton, usePaged } from '../../components/ui'
import { IconPlus } from '../../components/icons'
import { t } from '../../i18n'
import { PurchaseStatusBadge } from './status'

export default function PurchasesPage() {
  const { can } = useAuth()
  const nav = useNavigate()
  const [params, setParams] = useSearchParams()
  const status = (params.get('status') ?? '') as PurchaseStatus | ''
  const q = params.get('q') ?? ''
  const search = useDeferredValue(q.trim())

  const { data, error, isLoading } = useQuery({
    queryKey: ['purchases', status, search],
    queryFn: () => api.get<PurchaseOrder[]>('/purchases' + qs({ status, q: search, limit: 200 })),
  })
  const paged = usePaged(data, 10)
  const set = (k: string, v: string) =>
    setParams((p) => {
      if (v) p.set(k, v)
      else p.delete(k)
      p.delete('page')
      return p
    }, { replace: k === 'q' })

  return (
    <>
      <PageHead title={t('Compras')} subtitle={t('Pide a tus proveedores y recibe la mercancía: el inventario y el costo promedio se actualizan solos.')}>
        {can.write && (
          <Link className="btn primary" to="/compras/nueva">
            <IconPlus width={16} aria-hidden="true" /> {t('Nueva orden de compra')}
          </Link>
        )}
      </PageHead>
      <div className="toolbar">
        <Segmented<PurchaseStatus | ''>
          label={t('Estado')}
          value={status}
          onChange={(s) => set('status', s)}
          options={[
            { value: '', label: t('Todas') },
            { value: 'draft', label: t('Borrador') },
            { value: 'sent', label: t('Enviadas') },
            { value: 'partial', label: t('Por completar') },
            { value: 'received', label: t('Recibidas') },
          ]}
        />
        <span className="spacer" />
        <input className="input search" placeholder={t('Número o proveedor…')} value={q} onChange={(e) => set('q', e.target.value)} aria-label={t('Buscar órdenes de compra')} type="search" autoComplete="off" spellCheck={false} />
      </div>
      <ErrorBox error={error} />
      <div className="table-wrap">
        {isLoading ? (
          <Skeleton />
        ) : !data?.length ? (
          <Empty title={t('No hay órdenes de compra con este filtro')} />
        ) : (
          <table>
            <thead>
              <tr>
                <th>{t('Número')}</th>
                <th>{t('Proveedor')}</th>
                <th>{t('Fecha')}</th>
                <th>{t('Entrega')}</th>
                <th>{t('Estado')}</th>
                <th className="num">{t('Total')}</th>
              </tr>
            </thead>
            <tbody>
              {paged.slice.map((o) => (
                <tr key={o.id} className="clickable" onClick={() => nav(`/compras/${o.id}`)}>
                  <td className="cell-main mono">
                    <Link to={`/compras/${o.id}`} onClick={(e) => e.stopPropagation()}>{o.number}</Link>
                  </td>
                  <td>{o.supplier_name}</td>
                  <td className="nowrap">{date(o.issue_date)}</td>
                  <td className="nowrap">{o.expected_date ? date(o.expected_date) : <span className="muted">—</span>}</td>
                  <td><PurchaseStatusBadge status={o.status} /></td>
                  <td className="num nowrap">{money(o.total)}</td>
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
