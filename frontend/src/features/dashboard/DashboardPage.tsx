import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { api } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { activityLabel, dateTime, money, moneyShort, monthLong, num, pct } from '../../lib/format'
import type { Dashboard } from '../../lib/types'
import { SalesBars } from '../../components/BarChart'
import { ErrorBox, Skeleton } from '../../components/ui'

export function DashboardPage() {
  const { me } = useAuth()
  const { data, error, isLoading } = useQuery({ queryKey: ['dashboard'], queryFn: () => api.get<Dashboard>('/dashboard') })

  if (isLoading) return <div className="panel"><Skeleton rows={8} label="Cargando tablero…" /></div>
  if (error || !data) return <ErrorBox error={error} />

  const k = data.kpis
  const now = new Date()
  const prevMonth = monthLong(new Date(now.getFullYear(), now.getMonth() - 1, 1))
  const openStages = data.pipeline.filter((s) => !s.is_won && !s.is_lost)
  const maxStage = Math.max(1, ...openStages.map((s) => s.value))
  const greeting = now.getHours() < 12 ? 'Buenos días' : now.getHours() < 19 ? 'Buenas tardes' : 'Buenas noches'

  return (
    <div className="stack">
      <p className="muted">
        {greeting}, {me?.name.split(' ')[0]}.
      </p>

      <section className="panel" aria-labelledby="ventas-mes">
        <div className="headline">
          <div>
            <h2 id="ventas-mes" className="muted" style={{ fontWeight: 500 }}>
              Facturado en {monthLong(now)}
            </h2>
            <div className="big">{moneyShort(k.sales_month)}</div>
            <p className="lead">
              {k.invoices_month} {k.invoices_month === 1 ? 'factura' : 'facturas'} hasta hoy. {prevMonth[0]?.toUpperCase() + prevMonth.slice(1)} cerró en{' '}
              <strong>{moneyShort(k.sales_prev_month)}</strong>.
            </p>
          </div>
          <SalesBars data={data.sales_by_month} />
        </div>
        <div className="kpis">
          <div className="kpi">
            <div className="label">Por cobrar</div>
            <div className="value">{moneyShort(k.receivable)}</div>
            <div className="hint">
              {k.overdue_count > 0 ? (
                <Link to="/ventas?status=overdue" style={{ color: 'var(--amber)' }}>
                  {moneyShort(k.overdue_amount)} vencido en {k.overdue_count} {k.overdue_count === 1 ? 'factura' : 'facturas'}
                </Link>
              ) : (
                'Nada vencido'
              )}
            </div>
          </div>
          <div className="kpi">
            <div className="label">Pipeline abierto</div>
            <div className="value">{moneyShort(k.open_pipeline)}</div>
            <div className="hint">{moneyShort(k.weighted_pipeline)} ponderado por probabilidad</div>
          </div>
          <div className="kpi">
            <div className="label">Ganado este mes</div>
            <div className="value">{moneyShort(k.won_month)}</div>
            <div className="hint">en negocios cerrados</div>
          </div>
          <div className="kpi">
            <div className="label">Tasa de cierre</div>
            <div className="value">{pct(k.win_rate)}</div>
            <div className="hint">últimos 90 días</div>
          </div>
        </div>
      </section>

      <div className="grid-2">
        <section className="panel">
          <div className="panel-head">
            <h2>Pipeline por etapa</h2>
            <Link to="/pipeline" className="small">
              Ver tablero
            </Link>
          </div>
          <div className="panel-body funnel">
            {openStages.map((s) => (
              <div className="funnel-row" key={s.stage_id}>
                <span>{s.stage}</span>
                <div className="funnel-track" aria-hidden="true">
                  <div className="funnel-fill" style={{ width: `${(s.value / maxStage) * 100}%` }} />
                </div>
                <span className="right">
                  {moneyShort(s.value)} <span className="muted small">({s.deals})</span>
                </span>
              </div>
            ))}
          </div>
        </section>

        <section className="panel">
          <div className="panel-head">
            <h2>Lo más vendido</h2>
            <span className="small muted">últimos 90 días</span>
          </div>
          <ul className="panel-list">
            {data.top_products.length === 0 && <li className="muted">Aún no hay facturas.</li>}
            {data.top_products.map((p) => (
              <li key={p.sku}>
                <div>
                  <div className="cell-main">{p.name}</div>
                  <div className="cell-sub">
                    {num(p.qty, 0)} uds, margen {p.revenue > 0 ? pct((p.margin / p.revenue) * 100) : '—'}
                  </div>
                </div>
                <strong>{moneyShort(p.revenue)}</strong>
              </li>
            ))}
          </ul>
        </section>
      </div>

      <div className="grid-3">
        <section className="panel">
          <div className="panel-head">
            <h2>Facturas vencidas</h2>
          </div>
          <ul className="panel-list">
            {data.overdue.length === 0 && <li className="muted">Ninguna. Buen trabajo de cartera.</li>}
            {data.overdue.map((o) => (
              <li key={o.id}>
                <div>
                  <Link to={`/ventas/${o.id}`} className="cell-main mono">
                    {o.number}
                  </Link>
                  <div className="cell-sub">
                    {o.customer}, {o.days_late} días de mora
                  </div>
                </div>
                <span className="nowrap">{money(o.balance)}</span>
              </li>
            ))}
          </ul>
        </section>

        <section className="panel">
          <div className="panel-head">
            <h2>Stock por reponer</h2>
          </div>
          <ul className="panel-list">
            {data.low_stock.length === 0 && <li className="muted">Todo el inventario está sobre el mínimo.</li>}
            {data.low_stock.map((p) => (
              <li key={p.id}>
                <div>
                  <div className="cell-main">{p.name}</div>
                  <div className="cell-sub mono">{p.sku}</div>
                </div>
                <span className="badge amber">
                  {num(p.stock, 0)} / mín {num(p.min_stock, 0)}
                </span>
              </li>
            ))}
          </ul>
        </section>

        <section className="panel">
          <div className="panel-head">
            <h2>Próximas actividades</h2>
            <Link to="/actividades" className="small">
              Todas
            </Link>
          </div>
          <ul className="panel-list">
            {data.upcoming_activities.length === 0 && <li className="muted">Sin pendientes.</li>}
            {data.upcoming_activities.map((a) => {
              const late = a.due_at && new Date(a.due_at) < now
              return (
                <li key={a.id}>
                  <div>
                    <div className="cell-main">{a.subject}</div>
                    <div className="cell-sub">
                      {activityLabel[a.kind]}
                      {a.contact_name && `, ${a.contact_name}`}
                    </div>
                  </div>
                  <span className={`small nowrap ${late ? 'delta-down' : 'muted'}`}>{dateTime(a.due_at)}</span>
                </li>
              )
            })}
          </ul>
        </section>
      </div>
    </div>
  )
}
