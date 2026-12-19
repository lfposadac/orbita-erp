import { useState, type FormEvent } from 'react'
import { useMutation } from '@tanstack/react-query'
import { api } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { ErrorBox, Field, Modal, useToast } from '../../components/ui'
import { t, tn } from '../../i18n'

interface MfaSetup {
  secret: string
  otpauth_url: string
  qr: string
}

/** Contraseña, verificación en dos pasos y sesiones abiertas (Ajustes > Seguridad). */
export function SecurityPanel() {
  return (
    <>
      <MfaSection />
      <PasswordSection />
      <SessionsSection />
    </>
  )
}

export function MfaSection({ required = false }: { required?: boolean }) {
  const { me, refresh } = useAuth()
  const toast = useToast()
  const [password, setPassword] = useState('')
  const [code, setCode] = useState('')
  const [setup, setSetup] = useState<MfaSetup | null>(null)
  const [codes, setCodes] = useState<string[] | null>(null)
  const [disabling, setDisabling] = useState(false)

  const start = useMutation({
    mutationFn: () => api.post<MfaSetup>('/me/mfa/setup', { password }),
    onSuccess: (s) => {
      setSetup(s)
      setPassword('')
    },
  })
  const enable = useMutation({
    mutationFn: () => api.post<{ recovery_codes: string[] }>('/me/mfa/enable', { code: code.replace(/\s/g, '') }),
    onSuccess: (r) => {
      setCodes(r.recovery_codes)
      setSetup(null)
      setCode('')
    },
  })

  const on = me?.mfa_enabled

  return (
    <section className="panel">
      <div className="panel-head">
        <h2>{t('Verificación en dos pasos')}</h2>
        {on ? <span className="badge green">{t('Activa')}</span> : <span className="badge">{t('Inactiva')}</span>}
      </div>
      <div className="panel-body stack">
        {required && !on && <div className="alert warn">{t('Tu empresa exige la verificación en dos pasos para tu rol. Actívala para seguir usando Órbita.')}</div>}
        <p className="muted">{t('Además de la contraseña, al entrar se pide un código de 6 dígitos de una app autenticadora (Google Authenticator, Microsoft Authenticator, 1Password, Aegis…).')}</p>

        {on && !codes && (
          <div className="row">
            <button className="btn danger" onClick={() => setDisabling(true)}>
              {t('Desactivar')}
            </button>
          </div>
        )}

        {!on && !setup && !codes && (
          <form
            className="row"
            style={{ alignItems: 'flex-end' }}
            onSubmit={(e: FormEvent) => {
              e.preventDefault()
              start.mutate()
            }}
          >
            <Field label={t('Confirma tu contraseña')}>
              <input className="input" type="password" autoComplete="current-password" required value={password} onChange={(e) => setPassword(e.target.value)} />
            </Field>
            <button className="btn primary" disabled={start.isPending}>
              {t('Configurar')}
            </button>
          </form>
        )}
        <ErrorBox error={start.error} />

        {setup && (
          <form
            className="mfa-setup"
            onSubmit={(e: FormEvent) => {
              e.preventDefault()
              enable.mutate()
            }}
          >
            <ol className="stack" style={{ gap: 14 }}>
              <li>
                {t('Escanea este código con tu app autenticadora.')}
                <img className="qr" src={setup.qr} width={180} height={180} alt={t('Código QR para agregar Órbita a tu app autenticadora')} />
              </li>
              <li>
                {t('¿No puedes escanear? Escribe esta clave en la app:')} <code className="mono" translate="no">{setup.secret.replace(/(.{4})/g, '$1 ').trim()}</code>
              </li>
              <li>
                <Field label={t('Código de 6 dígitos que muestra la app')}>
                  <input className="input mono" inputMode="numeric" autoComplete="one-time-code" pattern="[0-9 ]{6,7}" maxLength={7} required value={code} onChange={(e) => setCode(e.target.value)} />
                </Field>
              </li>
            </ol>
            <ErrorBox error={enable.error} />
            <div className="row">
              <button className="btn primary" disabled={enable.isPending}>
                {t('Activar')}
              </button>
              <button type="button" className="btn" onClick={() => setSetup(null)}>
                {t('Cancelar')}
              </button>
            </div>
          </form>
        )}

        {codes && (
          <div className="stack" role="status">
            <div className="alert info">{t('Guarda estos códigos de recuperación en un lugar seguro. Cada uno sirve una vez si pierdes el teléfono. No los volveremos a mostrar.')}</div>
            <ul className="recovery-codes mono" translate="no">
              {codes.map((c) => (
                <li key={c}>{c}</li>
              ))}
            </ul>
            <div className="row">
              <button
                className="btn"
                onClick={() => {
                  void navigator.clipboard?.writeText(codes.join('\n')).then(() => toast(t('Códigos copiados')))
                }}
              >
                {t('Copiar')}
              </button>
              <button
                className="btn primary"
                onClick={async () => {
                  setCodes(null)
                  await refresh()
                  toast(t('Verificación en dos pasos activada. Cerramos tus otras sesiones.'))
                }}
              >
                {t('Ya los guardé')}
              </button>
            </div>
          </div>
        )}
      </div>
      {disabling && <DisableMfa onClose={() => setDisabling(false)} />}
    </section>
  )
}

function DisableMfa({ onClose }: { onClose: () => void }) {
  const { refresh } = useAuth()
  const toast = useToast()
  const [password, setPassword] = useState('')
  const [code, setCode] = useState('')
  const save = useMutation({
    mutationFn: () => {
      const c = code.trim()
      return api.post('/me/mfa/disable', /^\d[\d ]{5,6}$/.test(c) ? { password, code: c.replace(/\s/g, '') } : { password, recovery_code: c })
    },
    onSuccess: async () => {
      await refresh()
      toast(t('Verificación en dos pasos desactivada'))
      onClose()
    },
  })
  return (
    <Modal
      open
      onClose={onClose}
      title={t('Desactivar la verificación en dos pasos')}
      footer={
        <>
          <button className="btn" onClick={onClose}>
            {t('Cancelar')}
          </button>
          <button className="btn danger" form="mfa-off" disabled={save.isPending}>
            {t('Desactivar')}
          </button>
        </>
      }
    >
      <form id="mfa-off" className="stack" onSubmit={(e) => { e.preventDefault(); save.mutate() }}>
        <p className="muted">{t('Tu cuenta quedará protegida solo con la contraseña.')}</p>
        <ErrorBox error={save.error} />
        <Field label={t('Contraseña')}>
          <input className="input" type="password" autoComplete="current-password" required value={password} onChange={(e) => setPassword(e.target.value)} />
        </Field>
        <Field label={t('Código de la app o de recuperación')}>
          <input className="input mono" autoComplete="one-time-code" required maxLength={24} value={code} onChange={(e) => setCode(e.target.value)} />
        </Field>
      </form>
    </Modal>
  )
}

function PasswordSection() {
  const toast = useToast()
  const [f, setF] = useState({ current: '', next: '', confirm: '' })
  const [mismatch, setMismatch] = useState(false)
  const save = useMutation({
    mutationFn: () => api.post('/me/password', { current_password: f.current, new_password: f.next }),
    onSuccess: () => {
      setF({ current: '', next: '', confirm: '' })
      toast(t('Contraseña actualizada. Cerramos tus otras sesiones.'))
    },
  })
  return (
    <section className="panel">
      <div className="panel-head">
        <h2>{t('Contraseña')}</h2>
      </div>
      <form
        className="panel-body form-grid"
        onSubmit={(e) => {
          e.preventDefault()
          const bad = f.next !== f.confirm
          setMismatch(bad)
          if (!bad) save.mutate()
        }}
      >
        <div className="full">
          <ErrorBox error={mismatch ? new Error(t('Las contraseñas nuevas no coinciden.')) : save.error} />
        </div>
        <Field label={t('Contraseña actual')} full>
          <input className="input" type="password" autoComplete="current-password" required value={f.current} onChange={(e) => setF({ ...f, current: e.target.value })} />
        </Field>
        <Field label={t('Contraseña nueva')} hint={t('Mínimo 10 caracteres, sin tu nombre ni el de la empresa.')}>
          <input className="input" type="password" autoComplete="new-password" required minLength={10} maxLength={72} value={f.next} onChange={(e) => setF({ ...f, next: e.target.value })} />
        </Field>
        <Field label={t('Repite la contraseña nueva')}>
          <input className="input" type="password" autoComplete="new-password" required minLength={10} maxLength={72} value={f.confirm} onChange={(e) => setF({ ...f, confirm: e.target.value })} />
        </Field>
        <div className="full">
          <button className="btn primary" disabled={save.isPending}>
            {t('Cambiar contraseña')}
          </button>
        </div>
      </form>
    </section>
  )
}

function SessionsSection() {
  const toast = useToast()
  const revoke = useMutation({
    mutationFn: () => api.post<{ other_sessions_revoked: number }>('/me/sessions/revoke'),
    onSuccess: (r) => toast(tn(r?.other_sessions_revoked ?? 0, 'Cerramos {n} sesión en otro dispositivo.', 'Cerramos {n} sesiones en otros dispositivos.')),
    onError: (e) => toast(e.message, 'error'),
  })
  return (
    <section className="panel">
      <div className="panel-head">
        <h2>{t('Sesiones')}</h2>
      </div>
      <div className="panel-body row" style={{ justifyContent: 'space-between' }}>
        <p className="muted" style={{ margin: 0 }}>{t('Si dejaste la sesión abierta en otro equipo o perdiste un teléfono, ciérrala desde aquí. Esta sesión sigue abierta.')}</p>
        <button className="btn" onClick={() => revoke.mutate()} disabled={revoke.isPending}>
          {t('Cerrar las demás sesiones')}
        </button>
      </div>
    </section>
  )
}
