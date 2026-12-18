import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { useMutation, useQueries, useQueryClient } from '@tanstack/react-query'
import { api, qs } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { date, docKindLabel, money, moneyShort } from '../../lib/format'
import type { Activity, Contact, Deal, SalesDocument, Stage } from '../../lib/types'
import { PageHead } from '../../components/Layout'
import { ErrorBox, StatusBadge, useToast } from '../../components/ui'
import { ContactForm } from './ContactForm'
import { ActivityForm } from '../activities/ActivityForm'
import { ActivityList } from '../activities/ActivitiesPage'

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
      toast('Contacto eliminado')
      nav('/contactos')
    },
    onError: (e) => toast(e.message, 'error'),
  })

  if (contact.isLoading) return <div className="loading">Cargando…</div>
  if (contact.error || !contact.data) return <ErrorBox error={contact.error} />
  const c = contact.data
  const stageName = new Map(stages.data?.map((s) => [s.id, s]) ?? [])
  const invoices = (docs.data ?? []).filter((d) => d.kind === 'invoice' && d.status !== 'void')
  const invoiced = invoices.reduce((s, d) => s + d.total, 0)
  const balance = invoices.reduce((s, d) => s + d.balance, 0)

  return (
    <>
      <PageHead
        title={c.name}
        subtitle={[c.kind === 'company' ? 'Empresa' : 'Persona', c.tax_id && `NIT ${c.tax_id}`, c.city].filter(Boolean).join(', ')}
      >
        {can.write && (
          <>
            <button
              className="btn danger"
              onClick={() => {
                if (confirm(`¿Eliminar a ${c.name}? Sus actividades también se borran.`)) remove.mutate()
              }}
            >
              Eliminar
            </button>
            <button className="btn" onClick={() => setEditing(true)}>
              Editar
            </button>
            <Link className="btn primary" to={`/ventas/nueva?contact=${c.id}`}>
              Nueva cotización
            </Link>
          </>
        )}
      </PageHead>

      <div className="grid-3" style={{ alignItems: 'start' }}>
        <div className="stack">
          <section className="panel">
            <div className="panel-head">
              <h2>Datos</h2>
            </div>
            <div className="panel-body stack" style={{ gap: 10 }}>
              {c.company_name && (
                <div>
                  <div className="cell-sub">Empresa</div>
                  <Link to={`/contactos/${c.company_id}`}>{c.company_name}</Link>
                </div>
              )}
              <Info label="Correo" value={c.email && <a href={`mailto:${c.email}`}>{c.email}</a>} />
              <Info label="Teléfono" value={c.phone} />
              <Info label="Dirección" value={c.address} />
              <Info label="Origen" value={c.source} />
              <Info label="Responsable" value={c.owner_name} />
              {c.tags.length > 0 && (
                <div className="row" style={{ gap: 4 }}>
                  {c.tags.map((t) => (
                    <span className="tag" key={t}>
                      {t}
                    </span>
                  ))}
                </div>
              )}
              {c.notes && <p className="small" style={{ whiteSpace: 'pre-wrap' }}>{c.notes}</p>}
            </div>
          </section>
          <section className="panel">
            <div className="panel-head">
              <h2>Cuenta</h2>
            </div>
            <div className="panel-body">
              <div className="cell-sub">Total facturado</div>
              <div style={{ fontSize: '1.4rem', fontWeight: 700 }}>{moneyShort(invoiced)}</div>
              <div className="cell-sub" style={{ marginTop: 10 }}>
                Saldo por cobrar
              </div>
              <div style={{ fontSize: '1.1rem', fontWeight: 600, color: balance > 0 ? 'var(--amber)' : undefined }}>{money(balance)}</div>
            </div>
          </section>
        </div>

        <div className="stack" style={{ gridColumn: 'span 2' }}>
          <section className="panel">
            <div className="panel-head">
              <h2>Actividad</h2>
              {can.write && (
                <button className="btn small" onClick={() => setAddingActivity(true)}>
                  Agregar
                </button>
              )}
            </div>
            <ActivityList items={activities.data ?? []} compact />
          </section>

          <section className="panel">
            <div className="panel-head">
              <h2>Negocios</h2>
            </div>
            <ul className="panel-list">
              {!deals.data?.length && <li className="muted">Sin negocios registrados.</li>}
              {deals.data?.map((d) => (
                <li key={d.id}>
                  <div>
                    <div className="cell-main">{d.title}</div>
                    <div className="cell-sub">Cierre esperado {date(d.expected_close)}</div>
                  </div>
                  <div className="row">
                    <span className="badge brand">{stageName.get(d.stage_id)?.name}</span>
                    <strong>{moneyShort(d.value)}</strong>
                  </div>
                </li>
              ))}
            </ul>
          </section>

          <section className="panel">
            <div className="panel-head">
              <h2>Documentos de venta</h2>
            </div>
            <ul className="panel-list">
              {!docs.data?.length && <li className="muted">Sin cotizaciones, pedidos ni facturas.</li>}
              {docs.data?.map((d) => (
                <li key={d.id}>
                  <div>
                    <Link to={`/ventas/${d.id}`} className="cell-main">
                      {docKindLabel[d.kind]} {d.number}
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
          </section>
        </div>
      </div>

      {editing && <ContactForm open contact={c} onClose={() => setEditing(false)} />}
      {addingActivity && <ActivityForm open contactId={c.id} onClose={() => setAddingActivity(false)} />}
    </>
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
