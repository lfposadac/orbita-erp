import { useState } from 'react'
import { Link } from 'react-router'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, qs } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { activityLabel, dateTime } from '../../lib/format'
import type { Activity } from '../../lib/types'
import { PageHead } from '../../components/Layout'
import { Empty, ErrorBox, Pager, Segmented, Skeleton, usePaged } from '../../components/ui'
import { IconPlus } from '../../components/icons'
import { ActivityForm } from './ActivityForm'
import { t } from '../../i18n'

export function ActivityList({ items, compact }: { items: Activity[]; compact?: boolean }) {
  const qc = useQueryClient()
  const { can } = useAuth()
  const toggle = useMutation({
    mutationFn: (a: Activity) => api.patch<Activity>(`/activities/${a.id}`, { done: !a.done }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['activities'] })
      qc.invalidateQueries({ queryKey: ['dashboard'] })
    },
  })
  const now = new Date()
  if (!items.length) return <Empty title={t('Sin actividades')}>{t('Programa una llamada o deja una nota.')}</Empty>
  return (
    <ul className="panel-list">
      {items.map((a) => {
        const late = !a.done && a.due_at && new Date(a.due_at) < now
        return (
          <li key={a.id}>
            <label className="check" style={{ flex: 1, alignItems: 'flex-start' }}>
              {a.kind !== 'note' && (
                <input type="checkbox" checked={a.done} disabled={!can.write || toggle.isPending} onChange={() => toggle.mutate(a)} style={{ marginTop: 4 }} aria-label={t('Marcar «{subject}» como hecha', { subject: a.subject })} />
              )}
              <span>
                <span className="cell-main" style={{ textDecoration: a.done && a.kind !== 'note' ? 'line-through' : undefined }}>
                  {a.subject}
                </span>
                <span className="cell-sub" style={{ display: 'block' }}>
                  {activityLabel(a.kind)}
                  {!compact && a.contact_name && (
                    <>
                      {` ${t('con')} `}
                      <Link to={`/contactos/${a.contact_id}`}>{a.contact_name}</Link>
                    </>
                  )}
                  {a.deal_title && `, ${t('negocio:')} ${a.deal_title}`}
                </span>
                {a.body && <span className="small" style={{ display: 'block', marginTop: 4 }}>{a.body}</span>}
              </span>
            </label>
            <span className={`small nowrap ${late ? 'delta-down' : 'muted'}`}>{late ? t('Vencida, {date}', { date: dateTime(a.due_at) }) : dateTime(a.due_at ?? a.created_at)}</span>
          </li>
        )
      })}
    </ul>
  )
}

export default function ActivitiesPage() {
  const { can } = useAuth()
  const [status, setStatusState] = useState<'open' | 'done' | ''>('open')
  const [creating, setCreating] = useState(false)
  const { data, error, isLoading } = useQuery({
    queryKey: ['activities', status],
    queryFn: () => api.get<Activity[]>('/activities' + qs({ status, limit: 200 })),
  })
  const paged = usePaged(data, 10)
  const setStatus = (s: 'open' | 'done' | '') => {
    setStatusState(s)
    paged.setPage(1)
  }
  return (
    <>
      <PageHead title={t('Actividades')} subtitle={t('Llamadas, reuniones y tareas del equipo.')}>
        {can.write && (
          <button className="btn primary" onClick={() => setCreating(true)}>
            <IconPlus width={16} aria-hidden="true" /> {t('Nueva actividad')}
          </button>
        )}
      </PageHead>
      <div className="toolbar">
        <Segmented
          label={t('Estado')}
          value={status}
          onChange={setStatus}
          options={[
            { value: 'open', label: t('Pendientes') },
            { value: 'done', label: t('Hechas') },
            { value: '', label: t('Todas') },
          ]}
        />
      </div>
      <ErrorBox error={error} />
      <div className="panel">
        {isLoading ? <Skeleton /> : <ActivityList items={paged.slice} />}
        <Pager {...paged} />
      </div>
      {creating && <ActivityForm open onClose={() => setCreating(false)} />}
    </>
  )
}
