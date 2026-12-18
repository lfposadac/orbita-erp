import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../lib/api'
import type { Contact, User } from '../../lib/types'
import { ErrorBox, Field, Modal, useToast } from '../../components/ui'
import { t } from '../../i18n'

type Draft = Pick<Contact, 'kind' | 'name' | 'email' | 'phone' | 'tax_id' | 'city' | 'address' | 'source' | 'notes'> & {
  company_id: string
  owner_id: string
  tags: string
}

const empty: Draft = { kind: 'company', name: '', email: '', phone: '', tax_id: '', city: '', address: '', source: '', notes: '', company_id: '', owner_id: '', tags: '' }

export function ContactForm(props: { open: boolean; onClose: () => void; contact?: Contact; onSaved?: (c: Contact) => void }) {
  const qc = useQueryClient()
  const toast = useToast()
  const c = props.contact
  const [d, setD] = useState<Draft>(() =>
    c ? { ...c, company_id: c.company_id ?? '', owner_id: c.owner_id ?? '', tags: c.tags.join(', ') } : empty,
  )
  const users = useQuery({ queryKey: ['users'], queryFn: () => api.get<User[]>('/users') })
  const companies = useQuery({
    queryKey: ['contacts', 'companies'],
    queryFn: () => api.get<Contact[]>('/contacts?kind=company&limit=200'),
    enabled: d.kind === 'person',
  })

  const save = useMutation({
    mutationFn: () => {
      const body = { ...d, tags: d.tags.split(',').map((tag) => tag.trim()).filter(Boolean), company_id: d.kind === 'person' ? d.company_id : '' }
      return c ? api.put<Contact>(`/contacts/${c.id}`, body) : api.post<Contact>('/contacts', body)
    },
    onSuccess: (saved) => {
      qc.invalidateQueries({ queryKey: ['contacts'] })
      toast(c ? t('Contacto actualizado') : t('Contacto creado'))
      props.onSaved?.(saved)
      props.onClose()
    },
  })

  const set = (k: keyof Draft) => (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>) =>
    setD({ ...d, [k]: e.target.value })

  function submit(e: FormEvent) {
    e.preventDefault()
    save.mutate()
  }

  return (
    <Modal
      open={props.open}
      onClose={props.onClose}
      title={c ? t('Editar contacto') : t('Nuevo contacto')}
      footer={
        <>
          <button className="btn" onClick={props.onClose}>
            {t('Cancelar')}
          </button>
          <button className="btn primary" form="contact-form" disabled={save.isPending}>
            {c ? t('Guardar cambios') : t('Crear contacto')}
          </button>
        </>
      }
    >
      <form id="contact-form" onSubmit={submit} className="form-grid">
        <div className="full">
          <ErrorBox error={save.error} />
        </div>
        <Field label={t('Tipo')}>
          <select className="input" value={d.kind} onChange={set('kind')}>
            <option value="company">{t('Empresa')}</option>
            <option value="person">{t('Persona')}</option>
          </select>
        </Field>
        <Field label={d.kind === 'company' ? t('Razón social') : t('Nombre completo')}>
          <input className="input" required value={d.name} onChange={set('name')} />
        </Field>
        {d.kind === 'person' && (
          <Field label={t('Empresa')} full>
            <select className="input" value={d.company_id} onChange={set('company_id')}>
              <option value="">{t('Sin empresa')}</option>
              {companies.data?.map((co) => (
                <option key={co.id} value={co.id}>
                  {co.name}
                </option>
              ))}
            </select>
          </Field>
        )}
        <Field label={t('Correo')}>
          <input className="input" type="email" value={d.email} onChange={set('email')} />
        </Field>
        <Field label={t('Teléfono')}>
          <input className="input" value={d.phone} onChange={set('phone')} />
        </Field>
        <Field label={d.kind === 'company' ? t('NIT') : t('Documento de identidad')}>
          <input className="input" value={d.tax_id} onChange={set('tax_id')} />
        </Field>
        <Field label={t('Ciudad')}>
          <input className="input" value={d.city} onChange={set('city')} />
        </Field>
        <Field label={t('Dirección')} full>
          <input className="input" value={d.address} onChange={set('address')} />
        </Field>
        <Field label={t('Origen')} hint={t('Cómo llegó: web, referido, feria…')}>
          <input className="input" value={d.source} onChange={set('source')} />
        </Field>
        <Field label={t('Responsable')}>
          <select className="input" value={d.owner_id} onChange={set('owner_id')}>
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
        <Field label={t('Etiquetas')} hint={t('Separadas por coma.')} full>
          <input className="input" value={d.tags} onChange={set('tags')} />
        </Field>
        <Field label={t('Notas')} full>
          <textarea className="input" value={d.notes} onChange={set('notes')} />
        </Field>
      </form>
    </Modal>
  )
}
