import { useEffect, useState, type FormEvent, type ReactNode } from 'react'
import { Link, useNavigate } from 'react-router'
import { api, IS_REMOTE_DEMO } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { author } from '../../lib/author'
import { ErrorBox, Field } from '../../components/ui'
import { LegalLinks } from '../../components/LegalLinks'
import type { MfaChallenge } from '../../lib/api'
import { Logo } from '../../components/icons'
import { t } from '../../i18n'
import { LangSwitch } from '../../i18n/react'

function Side() {
  return (
    <aside className="auth-side">
      <Link to="/" className="brand" style={{ padding: 0 }} aria-label={t('Órbita, ir al inicio')}>
        <Logo /> <span translate="no">Órbita</span>
      </Link>
      <div className="stack" style={{ gap: 22 }}>
        <h1>
          {t('Vende, factura y cobra')} <em>{t('sin perder el hilo.')}</em>
        </h1>
        <ul>
          <li>{t('Pipeline comercial con probabilidad de cierre')}</li>
          <li>{t('Cotización, pedido y factura sin volver a digitar')}</li>
          <li>{t('Inventario que se descuenta solo al confirmar pedidos')}</li>
          <li>{t('Un asistente que responde con tus datos, con el modelo de IA que elijas')}</li>
        </ul>
      </div>
      <div className="stack" style={{ gap: 8 }}>
        <p className="small muted">
          {t('Hecho por')} <Link to="/autor">{author.name}</Link>
        </p>
        <LegalLinks />
      </div>
    </aside>
  )
}

type ServerState = 'waking' | 'up' | 'down'

/** En la demo pública el servidor gratuito duerme: se despierta en cuanto se abre la página. */
function useServerWake(): ServerState {
  const [state, setState] = useState<ServerState>(IS_REMOTE_DEMO ? 'waking' : 'up')
  useEffect(() => {
    if (!IS_REMOTE_DEMO) return
    api
      .wake()
      .then(() => {
        setState('up')
        void api.demoOpened() // conteo anónimo de aperturas de la demo
      })
      .catch(() => setState('down'))
  }, [])
  return state
}

function ServerBanner({ state }: { state: ServerState }) {
  if (state === 'up') return null
  return (
    <div className={`alert ${state === 'waking' ? 'warn' : ''}`} role="status" aria-live="polite">
      {state === 'waking'
        ? t('Despertando el servidor gratuito… la primera visita puede tardar hasta un minuto.')
        : t('El servidor no respondió. Revisa tu conexión y recarga la página.')}
    </div>
  )
}

function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <div className="auth">
      <Side />
      <main className="auth-form">{children}</main>
    </div>
  )
}

export function LoginPage() {
  const { login, logoutReason } = useAuth()
  const [challenge, setChallenge] = useState<MfaChallenge | null>(null)
  const nav = useNavigate()
  const server = useServerWake()
  const [email, setEmail] = useState(IS_REMOTE_DEMO ? 'demo@orbita.dev' : '')
  const [password, setPassword] = useState(IS_REMOTE_DEMO ? 'demo-orbita-2026' : '')
  const [error, setError] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      const c = await login(email, password)
      if (c) setChallenge(c)
      else nav('/')
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  if (challenge) {
    return (
      <AuthLayout>
        <MfaStep challenge={challenge} onCancel={() => setChallenge(null)} />
      </AuthLayout>
    )
  }

  return (
    <AuthLayout>
      <form onSubmit={submit} aria-labelledby="login-title">
        <div className="row" style={{ justifyContent: 'space-between', alignItems: 'center' }}>
          <h1 id="login-title">{t('Iniciar sesión')}</h1>
          <LangSwitch />
        </div>
        {logoutReason && <div className="alert info">{logoutReason}</div>}
        <ServerBanner state={server} />
        <ErrorBox error={error} />
        <Field label={t('Correo')}>
          <input className="input" type="email" name="email" autoComplete="username" spellCheck={false} required maxLength={254} value={email} onChange={(e) => setEmail(e.target.value)} />
        </Field>
        <Field label={t('Contraseña')}>
          <input className="input" type="password" name="password" autoComplete="current-password" required maxLength={72} value={password} onChange={(e) => setPassword(e.target.value)} />
        </Field>
        <button className="btn primary" disabled={busy} style={{ justifyContent: 'center', padding: '11px 16px' }}>
          {busy ? t('Entrando…') : t('Entrar')}
        </button>
        <p className="small muted">
          {t('Por seguridad registramos la IP y el navegador de cada inicio de sesión.')} <Link to="/legal/privacidad">{t('Política de privacidad')}</Link>
        </p>
        {IS_REMOTE_DEMO ? (
          <p className="demo-hint">
            {t('Demo pública: los datos son de ejemplo y se recrean cada vez que el servidor arranca. Prueba convertir una cotización en pedido y facturarla.')}
          </p>
        ) : (
          <>
            <p className="small muted">
              {t('¿Tu empresa aún no usa Órbita?')} <Link to="/registro">{t('Crear una cuenta')}</Link>
            </p>
            <p className="demo-hint">
              Demo: <strong>demo@orbita.dev</strong> / <strong>demo-orbita-2026</strong>
            </p>
          </>
        )}
      </form>
    </AuthLayout>
  )
}

/** Segundo paso del login: código de la app autenticadora o de recuperación. */
function MfaStep({ challenge, onCancel }: { challenge: MfaChallenge; onCancel: () => void }) {
  const { verifyMfa } = useAuth()
  const nav = useNavigate()
  const [recovery, setRecovery] = useState(false)
  const [code, setCode] = useState('')
  const [error, setError] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await verifyMfa(recovery ? { mfa_token: challenge.mfa_token, recovery_code: code } : { mfa_token: challenge.mfa_token, code: code.replace(/\s/g, '') })
      nav('/')
    } catch (err) {
      setError(err)
      setCode('')
    } finally {
      setBusy(false)
    }
  }

  return (
    <form onSubmit={submit} aria-labelledby="mfa-title">
      <h1 id="mfa-title">{t('Verificación en dos pasos')}</h1>
      <p className="muted">
        {recovery ? t('Escribe uno de tus códigos de recuperación. Cada código sirve una sola vez.') : t('Escribe el código de 6 dígitos que muestra tu app autenticadora.')}
      </p>
      <ErrorBox error={error} />
      {recovery ? (
        <Field label={t('Código de recuperación')}>
          <input className="input mono" name="recovery" autoComplete="off" spellCheck={false} autoCapitalize="characters" required maxLength={24} value={code} onChange={(e) => setCode(e.target.value)} autoFocus />
        </Field>
      ) : (
        <Field label={t('Código de verificación')}>
          <input className="input mono" name="otp" inputMode="numeric" autoComplete="one-time-code" pattern="[0-9 ]{6,7}" required maxLength={7} value={code} onChange={(e) => setCode(e.target.value)} autoFocus />
        </Field>
      )}
      <button className="btn primary" disabled={busy} style={{ justifyContent: 'center', padding: '11px 16px' }}>
        {busy ? t('Verificando…') : t('Verificar')}
      </button>
      <div className="row" style={{ justifyContent: 'space-between' }}>
        <button type="button" className="linklike" onClick={() => { setRecovery(!recovery); setCode(''); setError(null) }}>
          {recovery ? t('Usar el código de la app') : t('Usar un código de recuperación')}
        </button>
        <button type="button" className="linklike" onClick={onCancel}>
          {t('Volver')}
        </button>
      </div>
    </form>
  )
}

/**
 * Fuerza de la contraseña (orientativa). El servidor exige 10–72 caracteres;
 * aquí se premia la longitud y la variedad y se castigan patrones obvios.
 */
function passwordScore(pw: string, context: string[]): number {
  if (pw.length < 10) return 0
  let score = 1
  if (pw.length >= 14) score++
  const classes = [/[a-z]/, /[A-Z]/, /\d/, /[^A-Za-z0-9]/].filter((r) => r.test(pw)).length
  if (classes >= 3) score++
  if (pw.length >= 18 || (classes === 4 && pw.length >= 12)) score++
  const lower = pw.toLowerCase()
  const weak = ['password', 'contraseña', 'qwerty', '123456', 'abcdef', 'orbita', ...context.filter((c) => c.length >= 3).map((c) => c.toLowerCase())]
  if (weak.some((w) => lower.includes(w)) || /(.)\1{3,}/.test(pw)) score = Math.min(score, 1)
  return score
}

const scoreLabel = () => [t('Muy corta'), t('Débil'), t('Aceptable'), t('Buena'), t('Fuerte')]

export function SignupPage() {
  const { signup } = useAuth()
  const nav = useNavigate()
  const [form, setForm] = useState({ company: '', name: '', email: '', password: '' })
  // Casillas sin marcar: la aceptación debe ser un acto expreso de la persona.
  const [acceptTerms, setAcceptTerms] = useState(false)
  const [acceptPrivacy, setAcceptPrivacy] = useState(false)
  const [error, setError] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)
  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement>) => setForm({ ...form, [k]: e.target.value })
  const score = passwordScore(form.password, [form.company, form.name, form.email.split('@')[0] ?? ''])

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (score < 2) {
      setError(new Error(t('Elige una contraseña más fuerte: al menos 10 caracteres, sin tu nombre ni el de la empresa.')))
      return
    }
    setBusy(true)
    setError(null)
    try {
      await signup({ ...form, accept_terms: acceptTerms, accept_privacy: acceptPrivacy })
      nav('/')
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <AuthLayout>
      <form onSubmit={submit} aria-labelledby="signup-title">
        <div className="row" style={{ justifyContent: 'space-between', alignItems: 'center' }}>
          <h1 id="signup-title">{t('Crear cuenta')}</h1>
          <LangSwitch />
        </div>
        <ErrorBox error={error} />
        <Field label={t('Empresa')}>
          <input className="input" name="organization" required maxLength={120} value={form.company} onChange={set('company')} autoComplete="organization" />
        </Field>
        <Field label={t('Tu nombre')}>
          <input className="input" name="name" required maxLength={120} value={form.name} onChange={set('name')} autoComplete="name" />
        </Field>
        <Field label={t('Correo')}>
          <input className="input" type="email" name="email" required maxLength={254} spellCheck={false} value={form.email} onChange={set('email')} autoComplete="email" />
        </Field>
        <Field label={t('Contraseña')} hint={form.password ? t('Fuerza: {level}', { level: scoreLabel()[score] ?? '' }) : t('Mínimo 10 caracteres. Una frase larga es mejor que símbolos raros.')}>
          <input className="input" type="password" name="new-password" required minLength={10} maxLength={72} value={form.password} onChange={set('password')} autoComplete="new-password" aria-describedby="strength" />
        </Field>
        <div className="strength" id="strength" aria-hidden="true">
          {[1, 2, 3, 4].map((i) => (
            <span key={i} className={score >= i ? 'on' : ''} />
          ))}
        </div>
        <fieldset className="consents">
          <legend className="sr-only">{t('Aceptación')}</legend>
          <label className="check">
            <input type="checkbox" required checked={acceptTerms} onChange={(e) => setAcceptTerms(e.target.checked)} />
            <span>
              {t('Acepto los')} <Link to="/legal/terminos" target="_blank">{t('términos y condiciones')}</Link>
            </span>
          </label>
          <label className="check">
            <input type="checkbox" required checked={acceptPrivacy} onChange={(e) => setAcceptPrivacy(e.target.checked)} />
            <span>
              {t('Autorizo el tratamiento de mis datos (nombre, correo y empresa) para crear y operar mi cuenta, según la')} <Link to="/legal/privacidad" target="_blank">{t('política de privacidad')}</Link>
            </span>
          </label>
          <p className="small muted">{t('No enviamos publicidad ni compartimos tus datos con fines comerciales.')}</p>
        </fieldset>
        <button className="btn primary" disabled={busy} style={{ justifyContent: 'center', padding: '11px 16px' }}>
          {busy ? t('Creando…') : t('Crear cuenta')}
        </button>
        <p className="small muted">
          {t('¿Ya tienes cuenta?')} <Link to="/">{t('Inicia sesión')}</Link>
        </p>
      </form>
    </AuthLayout>
  )
}
