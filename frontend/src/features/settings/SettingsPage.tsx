import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { dateTime, roleLabel } from '../../lib/format'
import type { AuditEntry, Role, User } from '../../lib/types'
import { PageHead } from '../../components/Layout'
import { ErrorBox, Field, Modal, Pager, Tabs, usePaged, useToast } from '../../components/ui'
import { useSearchParams } from 'react-router'
import { t } from '../../i18n'
import { SecurityPanel } from './SecurityPanel'
import { PrivacyPanel } from './PrivacyPanel'
import { EInvoicingPanel } from '../einvoicing/EInvoicingPanel'

const actionLabel = (): Record<string, string> => ({
  create: t('creó'), update: t('editó'), delete: t('eliminó'), move: t('movió'), convert: t('convirtió'), cancel: t('anuló'),
  payment: t('registró pago en'), status: t('cambió estado de'), adjust: t('ajustó stock de'),
  emit: t('emitió como electrónica la'), send: t('reenvió a la DIAN la'),
})
// Eventos de seguridad (entity = 'security'): frase completa por acción.
const securityLabel = (): Record<string, string> => ({
  signup: t('creó la cuenta'), login_success: t('inició sesión'), login_failed: t('falló un inicio de sesión'),
  mfa_failed: t('falló un código de verificación'), mfa_locked: t('quedó bloqueado por códigos incorrectos'),
  mfa_enabled: t('activó la verificación en dos pasos'), mfa_disabled: t('desactivó la verificación en dos pasos'),
  mfa_recovery_used: t('usó un código de recuperación'), password_changed: t('cambió su contraseña'),
  sessions_revoked: t('cerró sus otras sesiones'), refresh_reuse_detected: t('reutilizó una sesión revocada (posible robo); se cerró'),
  reauth_failed: t('falló al confirmar su contraseña'), consent_accepted: t('aceptó los documentos legales'),
  personal_data_exported: t('descargó sus datos personales'), tenant_exported: t('descargó los datos de la empresa'),
})
const entityLabel = (): Record<string, string> => ({
  contact: t('contacto'), deal: t('negocio'), product: t('producto'), quote: t('cotización'), order: t('pedido'), invoice: t('factura'), user: t('usuario'), settings: t('configuración'),
  einvoice: t('factura'), einvoice_profile: t('datos fiscales'), billing_resolution: t('resolución de numeración'),
})
type SettingsTab = 'company' | 'team' | 'einvoicing' | 'security' | 'privacy' | 'audit'
const TABS: SettingsTab[] = ['company', 'team', 'security', 'privacy']

export default function SettingsPage() {
  const { me, can, refresh } = useAuth()
  const qc = useQueryClient()
  const toast = useToast()
  const [company, setCompany] = useState(me?.company ?? '')
  const [currency, setCurrency] = useState(me?.currency ?? 'COP')
  const [taxRate, setTaxRate] = useState(me?.tax_rate ?? 19)
  const [requireMfa, setRequireMfa] = useState(me?.require_mfa_admins ?? false)
  const [removing, setRemoving] = useState<User | null>(null)
  const [inviting, setInviting] = useState(false)

  const users = useQuery({ queryKey: ['users'], queryFn: () => api.get<User[]>('/users') })
  const audit = useQuery({ queryKey: ['audit'], queryFn: () => api.get<AuditEntry[]>('/audit?limit=100'), enabled: can.manage })
  const auditPage = usePaged(audit.data, 10)
  const [params, setParams] = useSearchParams()
  const tabParam = params.get('tab')
  const managerTab = (tabParam === 'audit' || tabParam === 'einvoicing') && can.manage
  const tab: SettingsTab = TABS.includes(tabParam as SettingsTab) || managerTab ? (tabParam as SettingsTab) : 'company'
  const setTab = (v: SettingsTab) => setParams({ tab: v }, { replace: true })

  const saveSettings = useMutation({
    mutationFn: () => api.put('/settings', { company, currency, tax_rate: taxRate, require_mfa_admins: requireMfa }),
    onSuccess: async () => {
      await refresh()
      toast(t('Configuración guardada'))
    },
  })
  const updateUser = useMutation({
    mutationFn: ({ id, ...body }: { id: string; role?: Role; active?: boolean }) => api.patch<User>(`/users/${id}`, body),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['users'] })
      toast(t('Usuario actualizado'))
    },
    onError: (e) => toast(e.message, 'error'),
  })

  function submit(e: FormEvent) {
    e.preventDefault()
    saveSettings.mutate()
  }

  return (
    <>
      <PageHead title={t('Ajustes')} subtitle={t('Empresa, equipo, facturación electrónica, seguridad, privacidad y auditoría.')} />
      <Tabs
        label={t('Secciones de ajustes')}
        value={tab}
        onChange={setTab}
        tabs={[
          { id: 'company', label: t('Empresa') },
          { id: 'team', label: t('Equipo'), badge: users.data?.length },
          ...(can.manage ? [{ id: 'einvoicing' as const, label: t('Facturación electrónica') }] : []),
          { id: 'security', label: t('Seguridad') },
          { id: 'privacy', label: t('Privacidad') },
          ...(can.manage ? [{ id: 'audit' as const, label: t('Auditoría') }] : []),
        ]}
      />
      <div className="stack" role="tabpanel" id={`panel-${tab}`} aria-labelledby={`tab-${tab}`} style={{ marginTop: 16 }}>
        {tab === 'company' && (
        <section className="panel">
          <div className="panel-head"><h2>{t('Empresa')}</h2></div>
          <form className="panel-body form-grid" onSubmit={submit}>
            <div className="full"><ErrorBox error={saveSettings.error} /></div>
            <Field label={t('Nombre')}>
              <input className="input" value={company} onChange={(e) => setCompany(e.target.value)} disabled={!can.manage} />
            </Field>
            <Field label={t('Moneda')} hint={t('Código ISO de 3 letras: COP, USD, MXN…')}>
              <input className="input" value={currency} maxLength={3} onChange={(e) => setCurrency(e.target.value.toUpperCase())} disabled={!can.manage} />
            </Field>
            <Field label={t('IVA por defecto %')}>
              <input className="input" type="number" min={0} max={100} step="any" value={taxRate} onChange={(e) => setTaxRate(Number(e.target.value))} disabled={!can.manage} />
            </Field>
            <div className="full">
              <label className="check">
                <input type="checkbox" checked={requireMfa} onChange={(e) => setRequireMfa(e.target.checked)} disabled={!can.manage} />
                <span>{t('Exigir verificación en dos pasos a dueños y administradores')}</span>
              </label>
              <small className="muted">{t('Quien no la tenga activa no podrá usar Órbita hasta configurarla.')}</small>
            </div>
            {can.manage && (
              <div className="full">
                <button className="btn primary" disabled={saveSettings.isPending}>{t('Guardar')}</button>
              </div>
            )}
          </form>
        </section>
        )}

        {tab === 'team' && (
        <section className="panel">
          <div className="panel-head">
            <h2>{t('Equipo')}</h2>
            {can.manage && <button className="btn small" onClick={() => setInviting(true)}>{t('Agregar usuario')}</button>}
          </div>
          <table>
            <thead>
              <tr><th>{t('Nombre')}</th><th>{t('Rol')}</th><th>{t('Estado')}</th><th /></tr>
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
                        roleLabel(u.role)
                      ) : (
                        <select className="input" style={{ maxWidth: 180 }} value={u.role} onChange={(e) => updateUser.mutate({ id: u.id, role: e.target.value as Role })} aria-label={t('Rol de {name}', { name: u.name })}>
                          <option value="admin">{t('Administrador')}</option>
                          <option value="sales">{t('Ventas')}</option>
                          <option value="viewer">{t('Solo lectura')}</option>
                        </select>
                      )}
                    </td>
                    <td>{u.active ? <span className="badge green">{t('Activo')}</span> : <span className="badge">{t('Inactivo')}</span>}</td>
                    <td className="right">
                      {!locked && (
                        <div className="row" style={{ justifyContent: 'flex-end' }}>
                          <button className="btn small" onClick={() => updateUser.mutate({ id: u.id, active: !u.active })}>
                            {u.active ? t('Desactivar') : t('Reactivar')}
                          </button>
                          {(u.role !== 'admin' || me?.role === 'owner') && (
                            <button className="btn small danger" onClick={() => setRemoving(u)} aria-label={t('Eliminar a {name}', { name: u.name })}>
                              {t('Eliminar')}
                            </button>
                          )}
                        </div>
                      )}
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </section>
        )}

        {tab === 'einvoicing' && can.manage && <EInvoicingPanel />}
        {tab === 'security' && <SecurityPanel />}
        {tab === 'privacy' && <PrivacyPanel />}

        {tab === 'audit' && can.manage && (
          <section className="panel">
            <div className="panel-head">
              <h2>{t('Auditoría')}</h2>
              <span className="small muted">{t('Últimos movimientos del equipo')}</span>
            </div>
            <ul className="panel-list">
              {auditPage.slice.map((a) => {
                const label = (a.data.number ?? a.data.name ?? a.data.sku ?? a.data.title ?? '') as string
                const who = a.user || (a.entity === 'security' ? t('Alguien') : t('Usuario eliminado'))
                return (
                  <li key={a.id}>
                    <span>
                      <strong>{who}</strong>{' '}
                      {a.entity === 'security' ? (
                        <span className={/failed|reuse|locked/.test(a.action) ? 'text-warn' : undefined}>{securityLabel()[a.action] ?? a.action}</span>
                      ) : (
                        <>
                          {actionLabel()[a.action] ?? a.action} {entityLabel()[a.entity] ?? a.entity} {label && <strong>{label}</strong>}
                        </>
                      )}
                    </span>
                    <span className="small muted nowrap">
                      {dateTime(a.created_at)}
                      {a.ip && <> · <span className="mono" translate="no">{a.ip}</span></>}
                    </span>
                  </li>
                )
              })}
            </ul>
            <Pager {...auditPage} />
          </section>
        )}
      </div>
      {inviting && <InviteForm onClose={() => setInviting(false)} />}
      {removing && <RemoveUser user={removing} onClose={() => setRemoving(null)} />}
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
      toast(t('Usuario creado. Compártele su contraseña por un canal seguro.'))
      onClose()
    },
  })
  return (
    <Modal
      open
      onClose={onClose}
      title={t('Agregar usuario')}
      footer={
        <>
          <button className="btn" onClick={onClose}>{t('Cancelar')}</button>
          <button className="btn primary" form="invite-form" disabled={save.isPending}>{t('Crear usuario')}</button>
        </>
      }
    >
      <form id="invite-form" className="form-grid" onSubmit={(e) => { e.preventDefault(); save.mutate() }}>
        <div className="full"><ErrorBox error={save.error} /></div>
        <Field label={t('Nombre')}><input className="input" required value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} /></Field>
        <Field label={t('Correo')}><input className="input" type="email" required value={f.email} onChange={(e) => setF({ ...f, email: e.target.value })} /></Field>
        <Field label={t('Contraseña temporal')} hint={t('Mínimo 10 caracteres.')}>
          <input className="input" type="password" required minLength={10} autoComplete="new-password" value={f.password} onChange={(e) => setF({ ...f, password: e.target.value })} />
        </Field>
        <Field label={t('Rol')}>
          <select className="input" value={f.role} onChange={(e) => setF({ ...f, role: e.target.value as Role })}>
            <option value="admin">{t('Administrador')}</option>
            <option value="sales">{t('Ventas')}</option>
            <option value="viewer">{t('Solo lectura')}</option>
          </select>
        </Field>
      </form>
    </Modal>
  )
}

function RemoveUser({ user, onClose }: { user: User; onClose: () => void }) {
  const qc = useQueryClient()
  const toast = useToast()
  const del = useMutation({
    mutationFn: () => api.del(`/users/${user.id}`),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['users'] })
      qc.invalidateQueries({ queryKey: ['audit'] })
      toast(t('Usuario eliminado'))
      onClose()
    },
  })
  return (
    <Modal
      open
      onClose={onClose}
      title={t('Eliminar a {name}', { name: user.name })}
      footer={
        <>
          <button className="btn" onClick={onClose}>{t('Cancelar')}</button>
          <button className="btn danger" onClick={() => del.mutate()} disabled={del.isPending}>{t('Eliminar definitivamente')}</button>
        </>
      }
    >
      <div className="stack">
        <ErrorBox error={del.error} />
        <p>{t('Se borran su usuario, sus sesiones y sus datos personales. Los registros que creó se conservan sin responsable y la bitácora guarda los eventos sin identificarlo.')}</p>
        <p className="muted">{t('Si solo quieres quitarle el acceso por un tiempo, usa «Desactivar».')}</p>
      </div>
    </Modal>
  )
}
