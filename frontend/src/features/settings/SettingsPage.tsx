import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { dateTime, roleLabel } from '../../lib/format'
import type { AuditEntry, Role, User } from '../../lib/types'
import { PageHead } from '../../components/Layout'
import { ErrorBox, Field, Modal, useToast } from '../../components/ui'

const actionLabel: Record<string, string> = {
  create: 'creó', update: 'editó', delete: 'eliminó', move: 'movió', convert: 'convirtió', cancel: 'anuló',
  payment: 'registró pago en', status: 'cambió estado de', adjust: 'ajustó stock de',
}
const entityLabel: Record<string, string> = {
  contact: 'contacto', deal: 'negocio', product: 'producto', quote: 'cotización', order: 'pedido', invoice: 'factura', user: 'usuario', settings: 'configuración',
}

export default function SettingsPage() {
  const { me, can, refresh } = useAuth()
  const qc = useQueryClient()
  const toast = useToast()
  const [company, setCompany] = useState(me?.company ?? '')
  const [currency, setCurrency] = useState(me?.currency ?? 'COP')
  const [taxRate, setTaxRate] = useState(me?.tax_rate ?? 19)
  const [inviting, setInviting] = useState(false)

  const users = useQuery({ queryKey: ['users'], queryFn: () => api.get<User[]>('/users') })
  const audit = useQuery({ queryKey: ['audit'], queryFn: () => api.get<AuditEntry[]>('/audit?limit=40'), enabled: can.manage })

  const saveSettings = useMutation({
    mutationFn: () => api.put('/settings', { company, currency, tax_rate: taxRate }),
    onSuccess: async () => {
      await refresh()
      toast('Configuración guardada')
    },
  })
  const updateUser = useMutation({
    mutationFn: ({ id, ...body }: { id: string; role?: Role; active?: boolean }) => api.patch<User>(`/users/${id}`, body),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['users'] })
      toast('Usuario actualizado')
    },
    onError: (e) => toast(e.message, 'error'),
  })

  function submit(e: FormEvent) {
    e.preventDefault()
    saveSettings.mutate()
  }

  return (
    <>
      <PageHead title="Ajustes" subtitle="Empresa, equipo y registro de auditoría." />
      <div className="stack">
        <section className="panel">
          <div className="panel-head"><h2>Empresa</h2></div>
          <form className="panel-body form-grid" onSubmit={submit}>
            <div className="full"><ErrorBox error={saveSettings.error} /></div>
            <Field label="Nombre">
              <input className="input" value={company} onChange={(e) => setCompany(e.target.value)} disabled={!can.manage} />
            </Field>
            <Field label="Moneda" hint="Código ISO de 3 letras: COP, USD, MXN…">
              <input className="input" value={currency} maxLength={3} onChange={(e) => setCurrency(e.target.value.toUpperCase())} disabled={!can.manage} />
            </Field>
            <Field label="IVA por defecto %">
              <input className="input" type="number" min={0} max={100} step="any" value={taxRate} onChange={(e) => setTaxRate(Number(e.target.value))} disabled={!can.manage} />
            </Field>
            {can.manage && (
              <div className="full">
                <button className="btn primary" disabled={saveSettings.isPending}>Guardar</button>
              </div>
            )}
          </form>
        </section>

        <section className="panel">
          <div className="panel-head">
            <h2>Equipo</h2>
            {can.manage && <button className="btn small" onClick={() => setInviting(true)}>Agregar usuario</button>}
          </div>
          <table>
            <thead>
              <tr><th>Nombre</th><th>Rol</th><th>Estado</th><th /></tr>
            </thead>
            <tbody>
              {users.data?.map((u) => {
                const locked = !can.manage || u.role === 'owner' || u.id === me?.id
                return (
                  <tr key={u.id}>
                    <td>
                      <div className="cell-main">{u.name}</div>
                      <div className="cell-sub">{u.email}</div>
                    </td>
                    <td>
                      {locked ? (
                        roleLabel[u.role]
                      ) : (
                        <select className="input" style={{ maxWidth: 180 }} value={u.role} onChange={(e) => updateUser.mutate({ id: u.id, role: e.target.value as Role })} aria-label={`Rol de ${u.name}`}>
                          <option value="admin">Administrador</option>
                          <option value="sales">Ventas</option>
                          <option value="viewer">Solo lectura</option>
                        </select>
                      )}
                    </td>
                    <td>{u.active ? <span className="badge green">Activo</span> : <span className="badge">Inactivo</span>}</td>
                    <td className="right">
                      {!locked && (
                        <button className="btn small" onClick={() => updateUser.mutate({ id: u.id, active: !u.active })}>
                          {u.active ? 'Desactivar' : 'Reactivar'}
                        </button>
                      )}
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </section>

        {can.manage && (
          <section className="panel">
            <div className="panel-head">
              <h2>Auditoría</h2>
              <span className="small muted">Últimos movimientos del equipo</span>
            </div>
            <ul className="panel-list">
              {audit.data?.map((a) => {
                const label = (a.data.number ?? a.data.name ?? a.data.sku ?? a.data.title ?? a.data.email ?? '') as string
                return (
                  <li key={a.id}>
                    <span>
                      <strong>{a.user || 'Sistema'}</strong> {actionLabel[a.action] ?? a.action} {entityLabel[a.entity] ?? a.entity} {label && <strong>{label}</strong>}
                    </span>
                    <span className="small muted nowrap">{dateTime(a.created_at)}</span>
                  </li>
                )
              })}
            </ul>
          </section>
        )}
      </div>
      {inviting && <InviteForm onClose={() => setInviting(false)} />}
    </>
  )
}

function InviteForm({ onClose }: { onClose: () => void }) {
  const qc = useQueryClient()
  const toast = useToast()
  const [f, setF] = useState({ name: '', email: '', password: '', role: 'sales' as Role })
  const save = useMutation({
    mutationFn: () => api.post<User>('/users', f),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['users'] })
      toast('Usuario creado. Compártele su contraseña por un canal seguro.')
      onClose()
    },
  })
  return (
    <Modal
      open
      onClose={onClose}
      title="Agregar usuario"
      footer={
        <>
          <button className="btn" onClick={onClose}>Cancelar</button>
          <button className="btn primary" form="invite-form" disabled={save.isPending}>Crear usuario</button>
        </>
      }
    >
      <form id="invite-form" className="form-grid" onSubmit={(e) => { e.preventDefault(); save.mutate() }}>
        <div className="full"><ErrorBox error={save.error} /></div>
        <Field label="Nombre"><input className="input" required value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} /></Field>
        <Field label="Correo"><input className="input" type="email" required value={f.email} onChange={(e) => setF({ ...f, email: e.target.value })} /></Field>
        <Field label="Contraseña temporal" hint="Mínimo 10 caracteres.">
          <input className="input" type="password" required minLength={10} autoComplete="new-password" value={f.password} onChange={(e) => setF({ ...f, password: e.target.value })} />
        </Field>
        <Field label="Rol">
          <select className="input" value={f.role} onChange={(e) => setF({ ...f, role: e.target.value as Role })}>
            <option value="admin">Administrador</option>
            <option value="sales">Ventas</option>
            <option value="viewer">Solo lectura</option>
          </select>
        </Field>
      </form>
    </Modal>
  )
}
