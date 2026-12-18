import { useDeferredValue, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useNavigate, useSearchParams } from 'react-router'
import { api, qs } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import type { Contact } from '../../lib/types'
import { PageHead } from '../../components/Layout'
import { Empty, ErrorBox, Pager, Segmented, Skeleton, usePaged } from '../../components/ui'
import { IconPlus } from '../../components/icons'
import { ContactForm } from './ContactForm'
import { t } from '../../i18n'

export default function ContactsPage() {
  const { can } = useAuth()
  const nav = useNavigate()
  // Filtros en la URL: se pueden compartir, recargar y volver atrás sin perderlos.
  const [params, setParams] = useSearchParams()
  const q = params.get('q') ?? ''
  const kind = (params.get('kind') ?? '') as '' | 'company' | 'person'
  const setParam = (k: string, v: string) => setParams((p) => { if (v) p.set(k, v); else p.delete(k); p.delete('page'); return p }, { replace: true })
  const [creating, setCreating] = useState(false)
  // La tabla se actualiza con el valor diferido: escribir nunca se traba.
  const search = useDeferredValue(q.trim())
  const { data, error, isLoading } = useQuery({
    queryKey: ['contacts', search, kind],
    queryFn: () => api.get<Contact[]>('/contacts' + qs({ q: search, kind, limit: 200 })),
  })
  const paged = usePaged(data, 10)

  return (
    <>
      <PageHead title={t('Contactos')} subtitle={t('Empresas y personas con las que trabajas.')}>
        {can.write && (
          <button className="btn primary" onClick={() => setCreating(true)}>
            <IconPlus width={16} aria-hidden="true" /> {t('Nuevo contacto')}
          </button>
        )}
      </PageHead>
      <div className="toolbar">
        <input className="input search" placeholder={t('Nombre, NIT, correo o ciudad…')} value={q} onChange={(e) => setParam('q', e.target.value)} aria-label={t('Buscar contactos')} type="search" autoComplete="off" spellCheck={false} />
        <Segmented
          label={t('Tipo de contacto')}
          value={kind}
          onChange={(v) => setParam('kind', v)}
          options={[
            { value: '', label: t('Todos') },
            { value: 'company', label: t('Empresas') },
            { value: 'person', label: t('Personas') },
          ]}
        />
      </div>
      <ErrorBox error={error} />
      <div className="table-wrap">
        {isLoading ? (
          <Skeleton />
        ) : !data?.length ? (
          <Empty title={search ? t('Sin resultados') : t('Aún no tienes contactos')}>
            {search ? t('Prueba con otra búsqueda.') : t('Crea el primero para empezar a registrar negocios y ventas.')}
          </Empty>
        ) : (
          <table>
            <thead>
              <tr>
                <th>{t('Nombre')}</th>
                <th>{t('Contacto')}</th>
                <th>{t('Ciudad')}</th>
                <th>{t('Etiquetas')}</th>
                <th>{t('Responsable')}</th>
              </tr>
            </thead>
            <tbody>
              {paged.slice.map((c) => (
                <tr key={c.id} className="clickable" onClick={() => nav(`/contactos/${c.id}`)}>
                  <td>
                    <div className="cell-main">{c.name}</div>
                    <div className="cell-sub">{c.kind === 'company' ? (c.tax_id ? `${t('NIT')} ${c.tax_id}` : t('Empresa')) : c.company_name || t('Persona')}</div>
                  </td>
                  <td>
                    <div>{c.email || <span className="muted">—</span>}</div>
                    <div className="cell-sub">{c.phone}</div>
                  </td>
                  <td>{c.city}</td>
                  <td>
                    <div className="row" style={{ gap: 4 }}>
                      {c.tags.map((tag) => (
                        <span className="tag" key={tag}>
                          {tag}
                        </span>
                      ))}
                    </div>
                  </td>
                  <td className="muted">{c.owner_name}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
        <Pager {...paged} />
      </div>
      {creating && <ContactForm open onClose={() => setCreating(false)} onSaved={(c) => nav(`/contactos/${c.id}`)} />}
    </>
  )
}
