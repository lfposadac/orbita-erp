import { useDeferredValue } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { useQuery } from '@tanstack/react-query'
import { api, qs } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { date, money } from '../../lib/format'
import type { DocKind, SalesDocument } from '../../lib/types'
import { PageHead } from '../../components/Layout'
import { Empty, ErrorBox, Segmented, Skeleton, StatusBadge } from '../../components/ui'
import { IconPlus } from '../../components/icons'

const statusOptions: Record<string, { value: string; label: string }[]> = {
  quote: [
    { value: '', label: 'Todas' },
    { value: 'draft', label: 'Borrador' },
    { value: 'sent', label: 'Enviadas' },
    { value: 'accepted', label: 'Aceptadas' },
  ],
  order: [
    { value: '', label: 'Todos' },
    { value: 'confirmed', label: 'Por facturar' },
    { value: 'delivered', label: 'Entregados' },
  ],
  invoice: [
    { value: '', label: 'Todas' },
    { value: 'issued', label: 'Pendientes' },
    { value: 'partial', label: 'Pago parcial' },
    { value: 'overdue', label: 'Vencidas' },
    { value: 'paid', label: 'Pagadas' },
  ],
}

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
  const setFilter = (k: DocKind, s = '') => setParams(s ? { kind: k, status: s } : { kind: k })
  const setQ = (v: string) => setParams((p) => { if (v) p.set('q', v); else p.delete('q'); return p }, { replace: true })

  return (
    <>
      <PageHead title="Ventas" subtitle="Cotiza, confirma el pedido y factura sin volver a digitar las líneas.">
        {can.write && (
          <Link className="btn primary" to="/ventas/nueva">
            <IconPlus width={16} aria-hidden="true" /> Nueva cotización
          </Link>
        )}
      </PageHead>
      <div className="toolbar">
        <Segmented
          label="Tipo de documento"
          value={kind}
          onChange={(k) => setFilter(k)}
          options={[
            { value: 'quote', label: 'Cotizaciones' },
            { value: 'order', label: 'Pedidos' },
            { value: 'invoice', label: 'Facturas' },
          ]}
        />
        <Segmented label="Estado" value={status} onChange={(s) => setFilter(kind, s)} options={statusOptions[kind] ?? []} />
        <span className="spacer" />
        <input className="input search" placeholder="Número o cliente…" value={q} onChange={(e) => setQ(e.target.value)} aria-label="Buscar documentos" type="search" autoComplete="off" spellCheck={false} />
      </div>
      <ErrorBox error={error} />
      <div className="table-wrap">
        {isLoading ? (
          <Skeleton />
        ) : !data?.length ? (
          <Empty title="No hay documentos con este filtro" />
        ) : (
          <table>
            <thead>
              <tr>
                <th>Número</th>
                <th>Cliente</th>
                <th>Fecha</th>
                {kind === 'invoice' && <th>Vence</th>}
                <th>Estado</th>
                <th className="num">Total</th>
                {kind === 'invoice' && <th className="num">Saldo</th>}
              </tr>
            </thead>
            <tbody>
              {data.map((d) => (
                <tr key={d.id} className="clickable" onClick={() => nav(`/ventas/${d.id}`)}>
                  <td className="cell-main mono">{d.number}</td>
                  <td>
                    <div>{d.contact_name}</div>
                    <div className="cell-sub">{d.owner_name}</div>
                  </td>
                  <td className="nowrap">{date(d.issue_date)}</td>
                  {kind === 'invoice' && <td className="nowrap">{date(d.due_date)}</td>}
                  <td>
                    <StatusBadge status={d.status} overdue={d.overdue} />
                  </td>
                  <td className="num nowrap">{money(d.total)}</td>
                  {kind === 'invoice' && <td className="num nowrap">{d.balance > 0 ? money(d.balance) : <span className="muted">—</span>}</td>}
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </>
  )
}
