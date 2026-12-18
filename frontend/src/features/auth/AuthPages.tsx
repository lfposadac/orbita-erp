import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { useAuth } from '../../lib/auth'
import { ErrorBox, Field } from '../../components/ui'
import { Logo } from '../../components/icons'

function Side() {
  return (
    <aside className="auth-side">
      <div className="brand">
        <Logo /> Órbita
      </div>
      <div>
        <h1>Clientes, inventario y facturación en un solo lugar.</h1>
        <ul>
          <li>Pipeline comercial con probabilidad de cierre</li>
          <li>Cotización, pedido y factura sin volver a digitar</li>
          <li>Inventario que se descuenta solo al confirmar pedidos</li>
          <li>Un asistente que responde con tus datos, con el modelo de IA que elijas</li>
        </ul>
      </div>
      <p className="small">Corre en tu propio servidor o en la nube, con tus datos bajo tu control.</p>
    </aside>
  )
}

export function LoginPage() {
  const { login } = useAuth()
  const nav = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await login(email, password)
      nav('/')
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="auth">
      <Side />
      <div className="auth-form">
        <form onSubmit={submit}>
          <h1>Iniciar sesión</h1>
          <ErrorBox error={error} />
          <Field label="Correo">
            <input className="input" type="email" autoComplete="email" required value={email} onChange={(e) => setEmail(e.target.value)} />
          </Field>
          <Field label="Contraseña">
            <input className="input" type="password" autoComplete="current-password" required value={password} onChange={(e) => setPassword(e.target.value)} />
          </Field>
          <button className="btn primary" disabled={busy}>
            {busy ? 'Entrando…' : 'Entrar'}
          </button>
          <p className="small muted">
            ¿Tu empresa aún no usa Órbita? <Link to="/registro">Crear una cuenta</Link>
          </p>
          <p className="demo-hint">
            Demo: <strong>demo@orbita.dev</strong> / <strong>demo-orbita-2026</strong>
          </p>
        </form>
      </div>
    </div>
  )
}

export function SignupPage() {
  const { signup } = useAuth()
  const nav = useNavigate()
  const [form, setForm] = useState({ company: '', name: '', email: '', password: '' })
  const [error, setError] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)
  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement>) => setForm({ ...form, [k]: e.target.value })

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await signup(form)
      nav('/')
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="auth">
      <Side />
      <div className="auth-form">
        <form onSubmit={submit}>
          <h1>Crear cuenta</h1>
          <ErrorBox error={error} />
          <Field label="Empresa">
            <input className="input" required value={form.company} onChange={set('company')} autoComplete="organization" />
          </Field>
          <Field label="Tu nombre">
            <input className="input" required value={form.name} onChange={set('name')} autoComplete="name" />
          </Field>
          <Field label="Correo">
            <input className="input" type="email" required value={form.email} onChange={set('email')} autoComplete="email" />
          </Field>
          <Field label="Contraseña" hint="Mínimo 10 caracteres.">
            <input className="input" type="password" required minLength={10} maxLength={72} value={form.password} onChange={set('password')} autoComplete="new-password" />
          </Field>
          <button className="btn primary" disabled={busy}>
            {busy ? 'Creando…' : 'Crear cuenta'}
          </button>
          <p className="small muted">
            ¿Ya tienes cuenta? <Link to="/">Inicia sesión</Link>
          </p>
        </form>
      </div>
    </div>
  )
}
