import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { api } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { activityLabel, dateTime, money, moneyShort, monthLong, num, pct, stageLabel } from '../../lib/format'
import type { Dashboard } from '../../lib/types'
import { SalesBars } from '../../components/BarChart'
import { ErrorBox, Skeleton, Tabs } from '../../components/ui'
import { t, tn } from '../../i18n'

export function DashboardPage() {
  const { me } = useAuth()
  const { data, error, isLoading } = useQuery({ queryKey: ['dashboard'], queryFn: () => api.get<Dashboard>('/dashboard') })
  // Los pendientes van en un selector de pestañas: el tablero cabe en una pantalla.
  const [tab, setTab] = useState<'overdue' | 'stock' | 'activities'>('overdue')

  if (isLoading) return <div className="panel"><Skeleton rows={8} label={t('Cargando tablero…')} /></div>
  if (error || !data) return <ErrorBox error={error} />

  const k = data.kpis
  const now = new Date()
  const prevMonth = monthLong(new Date(now.getFullYear(), now.getMonth() - 1, 1))
  const openStages = data.pipeline.filter((s) => !s.is_won && !s.is_lost)
  const maxStage = Math.max(1, ...openStages.map((s) => s.value))
  const greeting = now.getHours() < 12 ? t('Buenos días') : now.getHours() < 19 ? t('Buenas tardes') : t('Buenas noches')

  return (
    <div className="stack">
      <p className="muted">
        {t('{greeting}, {name}.', { greeting, name: me?.name.split(' ')[0] ?? '' })}
      </p>

      <section className="panel" aria-labelledby="ventas-mes">
        <div className="headline">
          <div>
            <h2 id="ventas-mes" className="muted" style={{ fontWeight: 500 }}>
              {t('Facturado en {month}', { month: monthLong(now) })}
            </h2>
            <div className="big">{moneyShort(k.sales_month)}</div>
            <p className="lead">
              {tn(k.invoices_month, '{n} factura hasta hoy.', '{n} facturas hasta hoy.')}{' '}
              {t('{month} cerró en', { month: prevMonth[0]?.toUpperCase() + prevMonth.slice(1) })} <strong>{moneyShort(k.sales_prev_month)}</strong>.
            </p>
          </div>
          <SalesBars data={data.sales_by_month} />
        </div>
        <div className="kpis">
          <div className="kpi">
            <div className="label">{t('Por cobrar')}</div>
            <div className="value">{moneyShort(k.receivable)}</div>
            <div className="hint">
              {k.overdue_count > 0 ? (
                <Link to="/ventas?status=overdue" style={{ color: 'var(--amber)' }}>
                  {tn(k.overdue_count, '{amount} vencido en {n} factura', '{amount} vencido en {n} facturas', { amount: moneyShort(k.overdue_amount) })}
                </Link>
              ) : (
                t('Nada vencido')
              )}
            </div>
          </div>
          <div className="kpi">
            <div className="label">{t('Pipeline abierto')}</div>
            <div className="value">{moneyShort(k.open_pipeline)}</div>
            <div className="hint">{t('{amount} ponderado por probabilidad', { amount: moneyShort(k.weighted_pipeline) })}</div>
          </div>
          <div className="kpi">
            <div className="label">{t('Ganado este mes')}</div>
            <div className="value">{moneyShort(k.won_month)}</div>
            <div className="hint">{t('en negocios cerrados')}</div>
          </div>
          <div className="kpi">
            <div className="label">{t('Tasa de cierre')}</div>
            <div className="value">{pct(k.win_rate)}</div>
            <div className="hint">{t('últimos 90 días')}</div>
          </div>
        </div>
      </section>

      <div className="grid-2">
        <section className="panel">
          <div className="panel-head">
            <h2>{t('Pipeline por etapa')}</h2>
            <Link to="/pipeline" className="small">
              {t('Ver tablero')}
            </Link>
          </div>
          <div className="panel-body funnel">
            {openStages.map((s) => (
              <div className="funnel-row" key={s.stage_id}>
                <span>{stageLabel(s.stage)}</span>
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
            <h2>{t('Lo más vendido')}</h2>
            <span className="small muted">{t('últimos 90 días')}</span>
          </div>
          <ul className="panel-list">
            {data.top_products.length === 0 && <li className="muted">{t('Aún no hay facturas.')}</li>}
            {data.top_products.slice(0, 5).map((p) => (
              <li key={p.sku}>
                <div>
                  <div className="cell-main">{p.name}</div>
                  <div className="cell-sub">
                    {t('{qty} uds, margen {margin}', { qty: num(p.qty, 0), margin: p.revenue > 0 ? pct((p.margin / p.revenue) * 100) : '—' })}
                  </div>
                </div>
                <strong>{moneyShort(p.revenue)}</strong>
              </li>
            ))}
          </ul>
        </section>
      </div>

      <section className="panel">
        <div className="row" style={{ justifyContent: 'space-between', alignItems: 'center', paddingRight: 14 }}>
          <Tabs
            label={t('Pendientes del negocio')}
            value={tab}
            onChange={setTab}
            tabs={[
              { id: 'overdue', label: t('Facturas vencidas'), badge: data.overdue.length },
              { id: 'stock', label: t('Stock por reponer'), badge: data.low_stock.length },
              { id: 'activities', label: t('Próximas actividades'), badge: data.upcoming_activities.length },
            ]}
          />
          <Link to={tab === 'overdue' ? '/ventas?status=overdue' : tab === 'stock' ? '/productos?stock=low' : '/actividades'} className="small">
            {t('Ver todo')}
          </Link>
        </div>
        <div role="tabpanel" id={`panel-${tab}`} aria-labelledby={`tab-${tab}`}>
          {tab === 'overdue' && (
              <ul className="panel-list">
                {data.overdue.length === 0 && <li className="muted">{t('Ninguna. Buen trabajo de cartera.')}</li>}
                {data.overdue.slice(0, 5).map((o) => (
                  <li key={o.id}>
                    <div>
                      <Link to={`/ventas/${o.id}`} className="cell-main mono">
                        {o.number}
                      </Link>
                      <div className="cell-sub">
                        {o.customer}, {tn(o.days_late, '{n} día de mora', '{n} días de mora')}
                      </div>
                    </div>
                    <span className="nowrap">{money(o.balance)}</span>
                  </li>
                ))}
              </ul>
          )}
          {tab === 'stock' && (
              <ul className="panel-list">
                {data.low_stock.length === 0 && <li className="muted">{t('Todo el inventario está sobre el mínimo.')}</li>}
                {data.low_stock.slice(0, 5).map((p) => (
                  <li key={p.id}>
                    <div>
                      <div className="cell-main">{p.name}</div>
                      <div className="cell-sub mono">{p.sku}</div>
                    </div>
                    <span className="badge amber">
                      {t('{stock} / mín {min}', { stock: num(p.stock, 0), min: num(p.min_stock, 0) })}
                    </span>
                  </li>
                ))}
              </ul>
          )}
          {tab === 'activities' && (
              <ul className="panel-list">
                {data.upcoming_activities.length === 0 && <li className="muted">{t('Sin pendientes.')}</li>}
                {data.upcoming_activities.slice(0, 5).map((a) => {
                  const late = a.due_at && new Date(a.due_at) < now
                  return (
                    <li key={a.id}>
                      <div>
                        <div className="cell-main">{a.subject}</div>
                        <div className="cell-sub">
                          {activityLabel(a.kind)}
                          {a.contact_name && `, ${a.contact_name}`}
                        </div>
                      </div>
                      <span className={`small nowrap ${late ? 'delta-down' : 'muted'}`}>{dateTime(a.due_at)}</span>
                    </li>
                  )
                })}
              </ul>
          )}
        </div>
      </section>
    </div>
  )
}
