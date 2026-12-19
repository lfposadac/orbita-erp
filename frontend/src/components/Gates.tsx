import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { useMutation } from '@tanstack/react-query'
import { api } from '../lib/api'
import { useAuth } from '../lib/auth'
import { ErrorBox } from './ui'
import { MfaSection } from '../features/settings/SecurityPanel'
import { t } from '../i18n'

/**
 * Pantallas que reemplazan el contenido hasta resolver un requisito:
 * - Documentos legales con versión nueva (o usuarios creados por un
 *   administrador, que nunca los aceptaron): se piden con casillas sin marcar
 *   y siempre se ofrece salir. No hay atajos para «aceptar sin leer».
 * - Verificación en dos pasos exigida por la empresa.
 */
export function Gates({ children }: { children: React.ReactNode }) {
  const { me } = useAuth()
  if (!me) return children
  if (me.pending_consents?.length) return <ConsentGate pending={me.pending_consents} />
  if (me.mfa_setup_required) return <MfaGate />
  return children
}

function ConsentGate({ pending }: { pending: ('terms' | 'privacy')[] }) {
  const { refresh, logout } = useAuth()
  const [terms, setTerms] = useState(!pending.includes('terms'))
  const [privacy, setPrivacy] = useState(!pending.includes('privacy'))
  const accept = useMutation({
    mutationFn: () => api.post('/me/consents', { kinds: pending }),
    onSuccess: () => refresh(),
  })
  function submit(e: FormEvent) {
    e.preventDefault()
    accept.mutate()
  }
  return (
    <section className="gate" aria-labelledby="gate-title">
      <h1 id="gate-title">{t('Antes de seguir')}</h1>
      <p className="muted">{t('Para usar Órbita necesitamos que aceptes la versión vigente de estos documentos. Léelos con calma: se abren en otra pestaña.')}</p>
      <form className="stack" onSubmit={submit}>
        <ErrorBox error={accept.error} />
        {pending.includes('terms') && (
          <label className="check">
            <input type="checkbox" required checked={terms} onChange={(e) => setTerms(e.target.checked)} />
            <span>
              {t('Acepto los')} <Link to="/legal/terminos" target="_blank">{t('términos y condiciones')}</Link>
            </span>
          </label>
        )}
        {pending.includes('privacy') && (
          <label className="check">
            <input type="checkbox" required checked={privacy} onChange={(e) => setPrivacy(e.target.checked)} />
            <span>
              {t('Autorizo el tratamiento de mis datos según la')} <Link to="/legal/privacidad" target="_blank">{t('política de privacidad')}</Link>
            </span>
          </label>
        )}
        <div className="row">
          <button className="btn primary" disabled={!terms || !privacy || accept.isPending}>
            {t('Continuar')}
          </button>
          <button type="button" className="btn" onClick={() => logout()}>
            {t('No acepto, cerrar sesión')}
          </button>
        </div>
      </form>
    </section>
  )
}

function MfaGate() {
  const { logout } = useAuth()
  return (
    <section className="gate" aria-labelledby="mfa-gate-title">
      <h1 id="mfa-gate-title">{t('Activa la verificación en dos pasos')}</h1>
      <MfaSection required />
      <button type="button" className="btn" onClick={() => logout()}>
        {t('Cerrar sesión')}
      </button>
    </section>
  )
}
