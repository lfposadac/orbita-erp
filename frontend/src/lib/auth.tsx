import { createContext, use, useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { api, session, tokenExpiry } from './api'
import type { Me } from './types'

// Controles de sesión del lado del cliente (defensa en profundidad; el servidor
// sigue siendo quien valida cada petición):
// - Cierre por inactividad: aviso a los 25 min, cierre a los 30.
// - Cierre al vencer el token, sin esperar al siguiente 401.
// - Cierre en todas las pestañas a la vez (BroadcastChannel).
// - Al cerrar sesión se borra la caché de datos, para que otra persona en el
//   mismo equipo no vea información del usuario anterior.

const IDLE_WARN_MS = 25 * 60_000
const IDLE_LOGOUT_MS = 30 * 60_000
const CHANNEL = 'orbita-auth'

interface AuthState {
  me: Me | null
  loading: boolean
  expiresAt: number | null
  idleWarning: boolean
  login: (email: string, password: string) => Promise<void>
  signup: (data: { company: string; name: string; email: string; password: string }) => Promise<void>
  logout: (reason?: string) => void
  refresh: () => Promise<void>
  stayActive: () => void
  logoutReason: string | null
  can: { write: boolean; manage: boolean }
}

const AuthContext = createContext<AuthState | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [me, setMe] = useState<Me | null>(null)
  const [loading, setLoading] = useState(() => session.get() !== null)
  const [expiresAt, setExpiresAt] = useState<number | null>(() => {
    const t = session.get()
    return t ? tokenExpiry(t) : null
  })
  const [idleWarning, setIdleWarning] = useState(false)
  const [logoutReason, setLogoutReason] = useState<string | null>(null)
  const lastActivity = useRef(0) // se fija al iniciar sesión o al recuperar la sesión
  const channel = useRef<BroadcastChannel | null>(null)
  const qc = useQueryClient()

  const clearLocal = useCallback(
    (reason?: string) => {
      session.clear()
      setMe(null)
      setExpiresAt(null)
      setIdleWarning(false)
      setLogoutReason(reason ?? null)
      qc.clear()
    },
    [qc],
  )

  const logout = useCallback(
    (reason?: string) => {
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
    session.onUnauthorized(() => logout('Tu sesión expiró. Vuelve a iniciar sesión.'))
    if ('BroadcastChannel' in window) {
      channel.current = new BroadcastChannel(CHANNEL)
      channel.current.onmessage = (e: MessageEvent<{ type: string }>) => {
        if (e.data?.type === 'logout') clearLocal('Cerraste sesión en otra pestaña.')
      }
    }
    if (session.get()) {
      api
        .get<Me>('/me')
        .then(setMe)
        .catch(() => logout())
        .finally(() => setLoading(false))
    }
    return () => channel.current?.close()
  }, [logout, clearLocal])

  // Vencimiento del token e inactividad.
  useEffect(() => {
    if (!me) return
    if (lastActivity.current === 0) lastActivity.current = Date.now()
    const mark = () => {
      lastActivity.current = Date.now()
    }
    const events = ['pointerdown', 'keydown', 'wheel', 'touchstart'] as const
    events.forEach((ev) => window.addEventListener(ev, mark, { passive: true }))
    const timer = window.setInterval(() => {
      const now = Date.now()
      if (expiresAt && now >= expiresAt) {
        logout('Tu sesión expiró. Vuelve a iniciar sesión.')
        return
      }
      const idle = now - lastActivity.current
      if (idle >= IDLE_LOGOUT_MS) logout('Cerramos tu sesión por inactividad.')
      else setIdleWarning(idle >= IDLE_WARN_MS)
    }, 15_000)
    return () => {
      events.forEach((ev) => window.removeEventListener(ev, mark))
      window.clearInterval(timer)
    }
  }, [me, expiresAt, logout])

  const start = useCallback((r: { token: string; user: Me }) => {
    session.set(r.token)
    lastActivity.current = Date.now()
    setExpiresAt(tokenExpiry(r.token))
    setLogoutReason(null)
    setMe(r.user)
  }, [])

  const login = useCallback(
    async (email: string, password: string) => {
      start(await api.post<{ token: string; user: Me }>('/auth/login', { email, password }))
    },
    [start],
  )

  const signup = useCallback(
    async (data: { company: string; name: string; email: string; password: string }) => {
      start(await api.post<{ token: string; user: Me }>('/auth/signup', data))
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
      expiresAt,
      idleWarning,
      login,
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
    [me, loading, expiresAt, idleWarning, login, signup, logout, refresh, stayActive, logoutReason],
  )
  return <AuthContext value={value}>{children}</AuthContext>
}

export function useAuth(): AuthState {
  const ctx = use(AuthContext)
  if (!ctx) throw new Error('useAuth fuera de AuthProvider')
  return ctx
}
