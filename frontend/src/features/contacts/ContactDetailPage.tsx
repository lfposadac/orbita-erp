import { useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router'
import { useMutation, useQueries, useQueryClient } from '@tanstack/react-query'
import { api, qs } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { date, docKindLabel, money, moneyShort, stageLabel } from '../../lib/format'
import type { Activity, Contact, Deal, SalesDocument, Stage } from '../../lib/types'
import { PageHead } from '../../components/Layout'
import { BackLink, ErrorBox, Pager, StatusBadge, Tabs, usePaged, useToast, Skeleton } from '../../components/ui'
import { ContactForm } from './ContactForm'
import { ActivityForm } from '../activities/ActivityForm'
import { ActivityList } from '../activities/ActivitiesPage'
import { t } from '../../i18n'

export default function ContactDetailPage() {
  const { id = '' } = useParams()
  const { can } = useAuth()
  const nav = useNavigate()
  const qc = useQueryClient()
  const toast = useToast()
  const [editing, setEditing] = useState(false)
  const [addingActivity, setAddingActivity] = useState(false)

  // Las cinco consultas son independientes: se piden en paralelo, sin cascada.
  const [contact, deals, stages, docs, activities] = useQueries({
    queries: [
      { queryKey: ['contacts', 'one', id], queryFn: () => api.get<Contact>(`/contacts/${id}`) },
      { queryKey: ['deals', { contact: id }], queryFn: () => api.get<Deal[]>('/deals' + qs({ contact_id: id })) },
      { queryKey: ['stages'], queryFn: () => api.get<Stage[]>('/stages') },
      { queryKey: ['documents', { contact: id }], queryFn: () => api.get<SalesDocument[]>('/documents' + qs({ contact_id: id, limit: 100 })) },
      { queryKey: ['activities', { contact: id }], queryFn: () => api.get<Activity[]>('/activities' + qs({ contact_id: id })) },
    ],
  })

  const remove = useMutation({
    mutationFn: () => api.del(`/contacts/${id}`),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['contacts'] })
      toast(t('Contacto eliminado'))
      nav('/contactos')
    },
    onError: (e) => toast(e.message, 'error'),
  })

  if (contact.isLoading) return <Skeleton />
  if (contact.error || !contact.data) return <ErrorBox error={contact.error} />
  const c = contact.data
  const stageName = new Map(stages.data?.map((s) => [s.id, s]) ?? [])
  const invoices = (docs.data ?? []).filter((d) => d.kind === 'invoice' && d.status !== 'void')
  const invoiced = invoices.reduce((s, d) => s + d.total, 0)
  const balance = invoices.reduce((s, d) => s + d.balance, 0)

  return (
    <>
      <BackLink to="/contactos" label={t('Volver a contactos')} />
      <PageHead
        title={c.name}
        subtitle={[c.kind === 'company' ? t('Empresa') : t('Persona'), c.tax_id && `${t('NIT')} ${c.tax_id}`, c.city].filter(Boolean).join(', ')}
      >
        {can.write && (
          <>
            <button
              className="btn danger"
              onClick={() => {
                if (confirm(t('¿Eliminar a {name}? Sus actividades también se borran.', { name: c.name }))) remove.mutate()
              }}
            >
              {t('Eliminar')}
            </button>
            <button className="btn" onClick={() => setEditing(true)}>
              {t('Editar')}
            </button>
            <Link className="btn primary" to={`/ventas/nueva?contact=${c.id}`}>
              {t('Nueva cotización')}
            </Link>
          </>
        )}
      </PageHead>

      <div className="grid-3" style={{ alignItems: 'start' }}>
        <div className="stack">
          <section className="panel">
            <div className="panel-head">
              <h2>{t('Datos')}</h2>
            </div>
            <div className="panel-body stack" style={{ gap: 10 }}>
              {c.company_name && (
                <div>
                  <div className="cell-sub">{t('Empresa')}</div>
                  <Link to={`/contactos/${c.company_id}`}>{c.company_name}</Link>
                </div>
              )}
              <Info label={t('Correo')} value={c.email && <a href={`mailto:${c.email}`}>{c.email}</a>} />
              <Info label={t('Teléfono')} value={c.phone} />
              <Info label={t('Dirección')} value={c.address} />
              <Info label={t('Origen')} value={c.source} />
              <Info label={t('Responsable')} value={c.owner_name} />
              {c.tags.length > 0 && (
                <div className="row" style={{ gap: 4 }}>
                  {c.tags.map((tag) => (
                    <span className="tag" key={tag}>
                      {tag}
                    </span>
                  ))}
                </div>
              )}
              {c.notes && <p className="small" style={{ whiteSpace: 'pre-wrap' }}>{c.notes}</p>}
            </div>
          </section>
          <section className="panel">
            <div className="panel-head">
              <h2>{t('Cuenta')}</h2>
            </div>
            <div className="panel-body">
              <div className="cell-sub">{t('Total facturado')}</div>
              <div style={{ fontSize: '1.4rem', fontWeight: 700 }}>{moneyShort(invoiced)}</div>
              <div className="cell-sub" style={{ marginTop: 10 }}>
                {t('Saldo por cobrar')}
              </div>
              <div style={{ fontSize: '1.1rem', fontWeight: 600, color: balance > 0 ? 'var(--amber)' : undefined }}>{money(balance)}</div>
            </div>
          </section>
        </div>

        <ContactTabs
          contactId={c.id}
          canWrite={can.write}
          activities={activities.data ?? []}
          deals={deals.data ?? []}
          docs={docs.data ?? []}
          stageName={(sid) => stageLabel(stageName.get(sid)?.name ?? '')}
          onAddActivity={() => setAddingActivity(true)}
        />
      </div>

      {editing && <ContactForm open contact={c} onClose={() => setEditing(false)} />}
      {addingActivity && <ActivityForm open contactId={c.id} onClose={() => setAddingActivity(false)} />}
    </>
  )
}

type TabId = 'activity' | 'deals' | 'docs'

/**
 * Actividad, negocios y documentos en un selector de pestañas con paginación,
 * en lugar de tres paneles apilados: la ficha cabe en una pantalla.
 */
function ContactTabs(props: {
  contactId: string
  canWrite: boolean
  activities: Activity[]
  deals: Deal[]
  docs: SalesDocument[]
  stageName: (id: string) => string
  onAddActivity: () => void
}) {
  const [params, setParams] = useSearchParams()
  const tab = (['activity', 'deals', 'docs'].includes(params.get('tab') ?? '') ? params.get('tab') : 'activity') as TabId
  const setTab = (v: TabId) => setParams((p) => { p.set('tab', v); p.delete('page'); return p }, { replace: true })
  const acts = usePaged(props.activities, 6)
  const deals = usePaged(props.deals, 6)
  const docs = usePaged(props.docs, 6)

  return (
    <section className="panel" style={{ gridColumn: 'span 2' }}>
      <div className="row" style={{ justifyContent: 'space-between', alignItems: 'center', paddingRight: 12 }}>
        <Tabs
          label={t('Historial del contacto')}
          value={tab}
          onChange={setTab}
          tabs={[
            { id: 'activity', label: t('Actividad'), badge: props.activities.length },
            { id: 'deals', label: t('Negocios'), badge: props.deals.length },
            { id: 'docs', label: t('Documentos de venta'), badge: props.docs.length },
          ]}
        />
        {props.canWrite && tab === 'activity' && (
          <button className="btn small" onClick={props.onAddActivity}>
            {t('Agregar')}
          </button>
        )}
      </div>

      <div role="tabpanel" id={`panel-${tab}`} aria-labelledby={`tab-${tab}`}>
        {tab === 'activity' && (
          <>
            <ActivityList items={acts.slice} compact />
            <Pager {...acts} />
          </>
        )}
        {tab === 'deals' && (
          <>
            <ul className="panel-list">
              {!props.deals.length && <li className="muted">{t('Sin negocios registrados.')}</li>}
              {deals.slice.map((d) => (
                <li key={d.id}>
                  <div>
                    <div className="cell-main">{d.title}</div>
                    <div className="cell-sub">{t('Cierre esperado {date}', { date: date(d.expected_close) })}</div>
                  </div>
                  <div className="row">
                    <span className="badge brand">{props.stageName(d.stage_id)}</span>
                    <strong>{moneyShort(d.value)}</strong>
                  </div>
                </li>
              ))}
            </ul>
            <Pager {...deals} />
          </>
        )}
        {tab === 'docs' && (
          <>
            <ul className="panel-list">
              {!props.docs.length && <li className="muted">{t('Sin cotizaciones, pedidos ni facturas.')}</li>}
              {docs.slice.map((d) => (
                <li key={d.id}>
                  <div>
                    <Link to={`/ventas/${d.id}`} className="cell-main">
                      {docKindLabel(d.kind)} <span className="mono">{d.number}</span>
                    </Link>
                    <div className="cell-sub">{date(d.issue_date)}</div>
                  </div>
                  <div className="row">
                    <StatusBadge status={d.status} overdue={d.overdue} />
                    <span className="nowrap">{money(d.total)}</span>
                  </div>
                </li>
              ))}
            </ul>
            <Pager {...docs} />
          </>
        )}
      </div>
    </section>
  )
}

function Info({ label, value }: { label: string; value: React.ReactNode }) {
  if (!value) return null
  return (
    <div>
      <div className="cell-sub">{label}</div>
      <div>{value}</div>
    </div>
  )
}
