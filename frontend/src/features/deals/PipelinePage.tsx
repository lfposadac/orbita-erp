import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { useMutation, useQueries, useQueryClient } from '@tanstack/react-query'
import { api } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { dateShort, moneyShort, stageLabel } from '../../lib/format'
import type { Contact, Deal, Stage, User } from '../../lib/types'
import { PageHead } from '../../components/Layout'
import { ErrorBox, Field, Modal, Skeleton, useToast } from '../../components/ui'
import { IconPlus } from '../../components/icons'
import { t } from '../../i18n'

const COLUMN_PREVIEW = 4

export default function PipelinePage() {
  const { can } = useAuth()
  const qc = useQueryClient()
  const toast = useToast()
  const [editing, setEditing] = useState<Deal | 'new' | null>(null)
  const [dragId, setDragId] = useState<string | null>(null)
  const [over, setOver] = useState<string | null>(null)
  // Cada columna muestra pocas tarjetas y se despliega bajo demanda: menos scroll.
  const [expanded, setExpanded] = useState<Set<string>>(new Set())
  const toggle = (id: string) => setExpanded((s) => { const n = new Set(s); if (n.has(id)) n.delete(id); else n.add(id); return n })

  const [stages, deals] = useQueries({
    queries: [
      { queryKey: ['stages'], queryFn: () => api.get<Stage[]>('/stages') },
      { queryKey: ['deals'], queryFn: () => api.get<Deal[]>('/deals') },
    ],
  })

  // Actualización optimista: la tarjeta se mueve al instante y se revierte si la API falla.
  const move = useMutation({
    mutationFn: ({ id, stage_id }: { id: string; stage_id: string }) => api.patch<Deal>(`/deals/${id}/stage`, { stage_id }),
    onMutate: async ({ id, stage_id }) => {
      await qc.cancelQueries({ queryKey: ['deals'] })
      const prev = qc.getQueryData<Deal[]>(['deals'])
      qc.setQueryData<Deal[]>(['deals'], (ds) => ds?.map((d) => (d.id === id ? { ...d, stage_id } : d)))
      return { prev }
    },
    onError: (e, _v, ctx) => {
      qc.setQueryData(['deals'], ctx?.prev)
      toast(e.message, 'error')
    },
    onSettled: () => {
      qc.invalidateQueries({ queryKey: ['deals'] })
      qc.invalidateQueries({ queryKey: ['dashboard'] })
    },
  })

  if (stages.isLoading || deals.isLoading) return <div className="panel"><Skeleton rows={6} label={t('Cargando pipeline…')} /></div>
  const error = stages.error ?? deals.error
  if (error) return <ErrorBox error={error} />

  const byStage = new Map<string, Deal[]>()
  for (const d of deals.data ?? []) byStage.set(d.stage_id, [...(byStage.get(d.stage_id) ?? []), d])
  const open = (stages.data ?? []).filter((s) => !s.is_won && !s.is_lost)
  const openTotal = open.reduce((sum, s) => sum + (byStage.get(s.id) ?? []).reduce((a, d) => a + d.value, 0), 0)

  return (
    <>
      <PageHead title={t('Pipeline')} subtitle={t('{amount} en negocios abiertos. Arrastra una tarjeta o usa su selector para cambiarla de etapa.', { amount: moneyShort(openTotal) })}>
        {can.write && (
          <button className="btn primary" onClick={() => setEditing('new')}>
            <IconPlus width={16} aria-hidden="true" /> {t('Nuevo negocio')}
          </button>
        )}
      </PageHead>
      <div className="board">
        {stages.data?.map((s) => {
          const items = byStage.get(s.id) ?? []
          const total = items.reduce((a, d) => a + d.value, 0)
          return (
            <section
              key={s.id}
              className={`column${s.is_won ? ' won' : s.is_lost ? ' lost' : ''}${over === s.id ? ' drop' : ''}`}
              aria-label={stageLabel(s.name)}
              onDragOver={(e) => {
                if (!can.write) return
                e.preventDefault()
                setOver(s.id)
              }}
              onDragLeave={() => setOver(null)}
              onDrop={(e) => {
                e.preventDefault()
                setOver(null)
                const deal = deals.data?.find((d) => d.id === dragId)
                if (deal && deal.stage_id !== s.id) move.mutate({ id: deal.id, stage_id: s.id })
              }}
            >
              <div className="column-head">
                <h3>{stageLabel(s.name)}</h3>
                <span>
                  {moneyShort(total)} ({items.length})
                </span>
              </div>
              {(expanded.has(s.id) ? items : items.slice(0, COLUMN_PREVIEW)).map((d) => (
                <article
                  key={d.id}
                  className="card"
                  draggable={can.write}
                  onDragStart={() => setDragId(d.id)}
                  onDragEnd={() => setDragId(null)}
                  onDoubleClick={() => can.write && setEditing(d)}
                >
                  <button className="title btn ghost" style={{ padding: 0, textAlign: 'left', whiteSpace: 'normal' }} onClick={() => can.write && setEditing(d)}>
                    {d.title}
                  </button>
                  {d.contact_id && (
                    <div className="small">
                      <Link to={`/contactos/${d.contact_id}`}>{d.contact_name}</Link>
                    </div>
                  )}
                  <div className="meta">
                    <strong style={{ color: 'var(--text)' }}>{moneyShort(d.value)}</strong>
                    <span>{s.is_won || s.is_lost ? dateShort(d.closed_at) : dateShort(d.expected_close)}</span>
                  </div>
                  {can.write && (
                    // Alternativa al arrastre para teclado, lectores de pantalla y
                    // un solo dedo (WCAG 2.1.1 y 2.5.7).
                    <select
                      className="input stage-select"
                      value={d.stage_id}
                      aria-label={t('Etapa de {title}', { title: d.title })}
                      onChange={(e) => move.mutate({ id: d.id, stage_id: e.target.value })}
                    >
                      {stages.data?.map((st) => (
                        <option key={st.id} value={st.id}>
                          {stageLabel(st.name)}
                        </option>
                      ))}
                    </select>
                  )}
                </article>
              ))}
              {items.length > COLUMN_PREVIEW && (
                <button type="button" className="btn ghost small column-more" aria-expanded={expanded.has(s.id)} onClick={() => toggle(s.id)}>
                  {expanded.has(s.id) ? t('Ver menos') : t('Ver {n} más', { n: items.length - COLUMN_PREVIEW })}
                </button>
              )}
            </section>
          )
        })}
      </div>
      {editing && <DealForm deal={editing === 'new' ? undefined : editing} stages={stages.data ?? []} onClose={() => setEditing(null)} />}
    </>
  )
}

function DealForm(props: { deal?: Deal; stages: Stage[]; onClose: () => void }) {
  const qc = useQueryClient()
  const toast = useToast()
  const d = props.deal
  const [form, setForm] = useState({
    title: d?.title ?? '',
    value: d?.value ?? 0,
    stage_id: d?.stage_id ?? props.stages[0]?.id ?? '',
    contact_id: d?.contact_id ?? '',
    owner_id: d?.owner_id ?? '',
    expected_close: d?.expected_close?.slice(0, 10) ?? '',
  })
  const [contacts, users] = useQueries({
    queries: [
      { queryKey: ['contacts', 'all-min'], queryFn: () => api.get<Contact[]>('/contacts?limit=200') },
      { queryKey: ['users'], queryFn: () => api.get<User[]>('/users') },
    ],
  })
  const save = useMutation({
    mutationFn: () => (d ? api.put<Deal>(`/deals/${d.id}`, form) : api.post<Deal>('/deals', form)),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['deals'] })
      qc.invalidateQueries({ queryKey: ['dashboard'] })
      toast(d ? t('Negocio actualizado') : t('Negocio creado'))
      props.onClose()
    },
  })
  const remove = useMutation({
    mutationFn: () => api.del(`/deals/${d!.id}`),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['deals'] })
      toast(t('Negocio eliminado'))
      props.onClose()
    },
  })
  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) =>
    setForm({ ...form, [k]: k === 'value' ? Number(e.target.value) : e.target.value })

  function submit(e: FormEvent) {
    e.preventDefault()
    save.mutate()
  }

  return (
    <Modal
      open
      onClose={props.onClose}
      title={d ? t('Editar negocio') : t('Nuevo negocio')}
      footer={
        <>
          {d && (
            <button className="btn danger" style={{ marginRight: 'auto' }} onClick={() => confirm(t('¿Eliminar este negocio?')) && remove.mutate()}>
              {t('Eliminar')}
            </button>
          )}
          <button className="btn" onClick={props.onClose}>
            {t('Cancelar')}
          </button>
          <button className="btn primary" form="deal-form" disabled={save.isPending}>
            {t('Guardar')}
          </button>
        </>
      }
    >
      <form id="deal-form" className="form-grid" onSubmit={submit}>
        <div className="full">
          <ErrorBox error={save.error ?? remove.error} />
        </div>
        <Field label={t('Título')} full>
          <input className="input" required value={form.title} onChange={set('title')} />
        </Field>
        <Field label={t('Valor estimado')}>
          <input className="input" type="number" min={0} step="any" value={form.value} onChange={set('value')} />
        </Field>
        <Field label={t('Etapa')}>
          <select className="input" value={form.stage_id} onChange={set('stage_id')}>
            {props.stages.map((s) => (
              <option key={s.id} value={s.id}>
                {stageLabel(s.name)} ({s.probability} %)
              </option>
            ))}
          </select>
        </Field>
        <Field label={t('Cliente')}>
          <select className="input" value={form.contact_id} onChange={set('contact_id')}>
            <option value="">{t('Sin cliente')}</option>
            {contacts.data?.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </select>
        </Field>
        <Field label={t('Cierre esperado')}>
          <input className="input" type="date" value={form.expected_close} onChange={set('expected_close')} />
        </Field>
        <Field label={t('Responsable')} full>
          <select className="input" value={form.owner_id} onChange={set('owner_id')}>
            <option value="">{t('Yo')}</option>
            {users.data
              ?.filter((u) => u.active)
              .map((u) => (
                <option key={u.id} value={u.id}>
                  {u.name}
                </option>
              ))}
          </select>
        </Field>
      </form>
    </Modal>
  )
}
