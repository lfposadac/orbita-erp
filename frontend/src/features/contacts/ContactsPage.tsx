import { useDeferredValue, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useNavigate, useSearchParams } from 'react-router'
import { api, qs } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import type { Contact } from '../../lib/types'
import { PageHead } from '../../components/Layout'
import { Empty, ErrorBox, Segmented, Skeleton } from '../../components/ui'
import { IconPlus } from '../../components/icons'
import { ContactForm } from './ContactForm'

export default function ContactsPage() {
  const { can } = useAuth()
  const nav = useNavigate()
  // Filtros en la URL: se pueden compartir, recargar y volver atrás sin perderlos.
  const [params, setParams] = useSearchParams()
  const q = params.get('q') ?? ''
  const kind = (params.get('kind') ?? '') as '' | 'company' | 'person'
  const setParam = (k: string, v: string) => setParams((p) => { if (v) p.set(k, v); else p.delete(k); return p }, { replace: true })
  const [creating, setCreating] = useState(false)
  // La tabla se actualiza con el valor diferido: escribir nunca se traba.
  const search = useDeferredValue(q.trim())
  const { data, error, isLoading } = useQuery({
    queryKey: ['contacts', search, kind],
    queryFn: () => api.get<Contact[]>('/contacts' + qs({ q: search, kind, limit: 200 })),
  })

  return (
    <>
      <PageHead title="Contactos" subtitle="Empresas y personas con las que trabajas.">
        {can.write && (
          <button className="btn primary" onClick={() => setCreating(true)}>
            <IconPlus width={16} aria-hidden="true" /> Nuevo contacto
          </button>
        )}
      </PageHead>
      <div className="toolbar">
        <input className="input search" placeholder="Nombre, NIT, correo o ciudad…" value={q} onChange={(e) => setParam('q', e.target.value)} aria-label="Buscar contactos" type="search" autoComplete="off" spellCheck={false} />
        <Segmented
          label="Tipo de contacto"
          value={kind}
          onChange={(v) => setParam('kind', v)}
          options={[
            { value: '', label: 'Todos' },
            { value: 'company', label: 'Empresas' },
            { value: 'person', label: 'Personas' },
          ]}
        />
      </div>
      <ErrorBox error={error} />
      <div className="table-wrap">
        {isLoading ? (
          <Skeleton />
        ) : !data?.length ? (
          <Empty title={search ? 'Sin resultados' : 'Aún no tienes contactos'}>
            {search ? 'Prueba con otra búsqueda.' : 'Crea el primero para empezar a registrar negocios y ventas.'}
          </Empty>
        ) : (
          <table>
            <thead>
              <tr>
                <th>Nombre</th>
                <th>Contacto</th>
                <th>Ciudad</th>
                <th>Etiquetas</th>
                <th>Responsable</th>
              </tr>
            </thead>
            <tbody>
              {data.map((c) => (
                <tr key={c.id} className="clickable" onClick={() => nav(`/contactos/${c.id}`)}>
                  <td>
                    <div className="cell-main">{c.name}</div>
                    <div className="cell-sub">{c.kind === 'company' ? (c.tax_id ? `NIT ${c.tax_id}` : 'Empresa') : c.company_name || 'Persona'}</div>
                  </td>
                  <td>
                    <div>{c.email || <span className="muted">—</span>}</div>
                    <div className="cell-sub">{c.phone}</div>
                  </td>
                  <td>{c.city}</td>
                  <td>
                    <div className="row" style={{ gap: 4 }}>
                      {c.tags.map((t) => (
                        <span className="tag" key={t}>
                          {t}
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
      </div>
      {creating && <ContactForm open onClose={() => setCreating(false)} onSaved={(c) => nav(`/contactos/${c.id}`)} />}
    </>
  )
}
