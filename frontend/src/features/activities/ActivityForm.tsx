import { useState, type FormEvent } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../../lib/api'
import type { Activity, ActivityKind } from '../../lib/types'
import { ErrorBox, Field, Modal, useToast } from '../../components/ui'
import { t } from '../../i18n'

export function ActivityForm(props: { open: boolean; onClose: () => void; contactId?: string; dealId?: string }) {
  const qc = useQueryClient()
  const toast = useToast()
  const [kind, setKind] = useState<ActivityKind>('call')
  const [subject, setSubject] = useState('')
  const [body, setBody] = useState('')
  const [due, setDue] = useState('')

  const save = useMutation({
    mutationFn: () =>
      api.post<Activity>('/activities', {
        kind,
        subject,
        body,
        due_at: due ? new Date(due).toISOString() : null,
        contact_id: props.contactId ?? null,
        deal_id: props.dealId ?? null,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['activities'] })
      qc.invalidateQueries({ queryKey: ['dashboard'] })
      toast(kind === 'note' ? t('Nota guardada') : t('Actividad programada'))
      props.onClose()
    },
  })

  function submit(e: FormEvent) {
    e.preventDefault()
    save.mutate()
  }

  return (
    <Modal
      open={props.open}
      onClose={props.onClose}
      title={t('Nueva actividad')}
      footer={
        <>
          <button className="btn" onClick={props.onClose}>
            {t('Cancelar')}
          </button>
          <button className="btn primary" form="activity-form" disabled={save.isPending}>
            {t('Guardar')}
          </button>
        </>
      }
    >
      <form id="activity-form" className="form-grid" onSubmit={submit}>
        <div className="full">
          <ErrorBox error={save.error} />
        </div>
        <Field label={t('Tipo')}>
          <select className="input" value={kind} onChange={(e) => setKind(e.target.value as ActivityKind)}>
            <option value="call">{t('Llamada')}</option>
            <option value="meeting">{t('Reunión')}</option>
            <option value="task">{t('Tarea')}</option>
            <option value="email">{t('Correo')}</option>
            <option value="note">{t('Nota')}</option>
          </select>
        </Field>
        {kind !== 'note' && (
          <Field label={t('Fecha y hora')}>
            <input className="input" type="datetime-local" value={due} onChange={(e) => setDue(e.target.value)} />
          </Field>
        )}
        <Field label={t('Asunto')} full>
          <input className="input" required value={subject} onChange={(e) => setSubject(e.target.value)} />
        </Field>
        <Field label={t('Detalle')} full>
          <textarea className="input" value={body} onChange={(e) => setBody(e.target.value)} />
        </Field>
      </form>
    </Modal>
  )
}
