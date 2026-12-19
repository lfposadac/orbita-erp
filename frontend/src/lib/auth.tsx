import { t } from '../i18n'
import { createContext, use, useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { api, endSession, onSessionLost, refreshSession, type AuthResponse, type MfaChallenge } from './api'
import { tokens } from './tokens'
import type { Me } from './types'

// Controles de sesión del lado del cliente (defensa en profundidad; el servidor
// sigue siendo quien valida cada petición):
// - Cierre por inactividad: aviso a los 25 min, cierre a los 30.
// - El access token dura 15 min y se renueva solo con el refresh token
//   (lib/api.ts). Si la renovación falla, la sesión se cierra.
// - Cerrar sesión revoca la sesión en el servidor, no solo en este navegador.
// - Cierre en todas las pestañas a la vez (BroadcastChannel).
// - Al cerrar sesión se borra la caché de datos, para que otra persona en el
//   mismo equipo no vea información del usuario anterior.

const IDLE_WARN_MS = 25 * 60_000
const IDLE_LOGOUT_MS = 30 * 60_000
const CHANNEL = 'orbita-auth'

interface AuthState {
  me: Me | null
  loading: boolean
  idleWarning: boolean
  /** Devuelve el desafío si la cuenta pide verificación en dos pasos. */
  login: (email: string, password: string) => Promise<MfaChallenge | null>
  /** Completa el login con el código del autenticador o uno de recuperación. */
  verifyMfa: (body: { mfa_token: string; code?: string; recovery_code?: string }) => Promise<void>
  signup: (data: SignupData) => Promise<void>
  logout: (reason?: string) => void
  refresh: () => Promise<void>
  stayActive: () => void
  logoutReason: string | null
  can: { write: boolean; manage: boolean }
}

export interface SignupData {
  company: string
  name: string
  email: string
  password: string
  accept_terms: boolean
  accept_privacy: boolean
}

const AuthContext = createContext<AuthState | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [me, setMe] = useState<Me | null>(null)
  const [loading, setLoading] = useState(() => tokens.refresh() !== null)
  const [idleWarning, setIdleWarning] = useState(false)
  const [logoutReason, setLogoutReason] = useState<string | null>(null)
  const lastActivity = useRef(0) // se fija al iniciar sesión o al recuperar la sesión
  const channel = useRef<BroadcastChannel | null>(null)
  const qc = useQueryClient()

  const clearLocal = useCallback(
    (reason?: string) => {
      tokens.clear()
      setMe(null)
      setIdleWarning(false)
      setLogoutReason(reason ?? null)
      qc.clear()
    },
    [qc],
  )

  const logout = useCallback(
    (reason?: string) => {
      void endSession() // revoca en el servidor; si falla la red, el token igual muere al rotar o vencer
      clearLocal(reason)
      channel.current?.postMessage({ type: 'logout' })
    },
    [clearLocal],
  )

  const refresh = useCallback(async () => {
    setMe(await api.get<Me>('/me'))
  }, [])

  // Sesión existente al cargar + cierre coordinado entre pestañas.
  useEffect(() => {
    onSessionLost(() => logout(t('Tu sesión expiró. Vuelve a iniciar sesión.')))
    if ('BroadcastChannel' in window) {
      channel.current = new BroadcastChannel(CHANNEL)
      channel.current.onmessage = (e: MessageEvent<{ type: string }>) => {
        if (e.data?.type === 'logout') clearLocal(t('Cerraste sesión en otra pestaña.'))
      }
    }
    // Tras recargar la pestaña solo queda el refresh token: se cambia por un
    // access token nuevo antes de pedir nada.
    if (tokens.refresh()) {
      refreshSession()
        .then((ok) => (ok ? api.get<Me>('/me').then(setMe) : clearLocal(t('Tu sesión expiró. Vuelve a iniciar sesión.'))))
        .catch(() => clearLocal())
        .finally(() => setLoading(false))
    }
    return () => channel.current?.close()
  }, [logout, clearLocal])

  // Inactividad.
  useEffect(() => {
    if (!me) return
    if (lastActivity.current === 0) lastActivity.current = Date.now()
    const mark = () => {
      lastActivity.current = Date.now()
    }
    const events = ['pointerdown', 'keydown', 'wheel', 'touchstart'] as const
    events.forEach((ev) => window.addEventListener(ev, mark, { passive: true }))
    const timer = window.setInterval(() => {
      const idle = Date.now() - lastActivity.current
      if (idle >= IDLE_LOGOUT_MS) logout(t('Cerramos tu sesión por inactividad.'))
      else setIdleWarning(idle >= IDLE_WARN_MS)
    }, 15_000)
    return () => {
      events.forEach((ev) => window.removeEventListener(ev, mark))
      window.clearInterval(timer)
    }
  }, [me, logout])

  const start = useCallback((r: AuthResponse) => {
    tokens.save(r)
    lastActivity.current = Date.now()
    setLogoutReason(null)
    setMe(r.user)
  }, [])

  const login = useCallback(
    async (email: string, password: string) => {
      const r = await api.auth('/auth/login', { email, password })
      if ('mfa_required' in r) return r
      start(r)
      return null
    },
    [start],
  )

  const verifyMfa = useCallback(
    async (body: { mfa_token: string; code?: string; recovery_code?: string }) => {
      start(await api.mfa(body))
    },
    [start],
  )

  const signup = useCallback(
    async (data: SignupData) => {
      const r = await api.auth('/auth/signup', data)
      if (!('mfa_required' in r)) start(r)
    },
    [start],
  )

  const stayActive = useCallback(() => {
    lastActivity.current = Date.now()
    setIdleWarning(false)
  }, [])

  const value = useMemo<AuthState>(
    () => ({
      me,
      loading,
      idleWarning,
      login,
      verifyMfa,
      signup,
      logout,
      refresh,
      stayActive,
      logoutReason,
      can: {
        write: !!me && me.role !== 'viewer',
        manage: !!me && (me.role === 'owner' || me.role === 'admin'),
      },
    }),
    [me, loading, idleWarning, login, verifyMfa, signup, logout, refresh, stayActive, logoutReason],
  )
  return <AuthContext value={value}>{children}</AuthContext>
}

export function useAuth(): AuthState {
  const ctx = use(AuthContext)
  if (!ctx) throw new Error('useAuth fuera de AuthProvider')
  return ctx
}
