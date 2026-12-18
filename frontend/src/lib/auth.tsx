import { createContext, use, useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { api, session } from './api'
import type { Me } from './types'

interface AuthState {
  me: Me | null
  loading: boolean
  login: (email: string, password: string) => Promise<void>
  signup: (data: { company: string; name: string; email: string; password: string }) => Promise<void>
  logout: () => void
  refresh: () => Promise<void>
  can: { write: boolean; manage: boolean }
}

const AuthContext = createContext<AuthState | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [me, setMe] = useState<Me | null>(null)
  const [loading, setLoading] = useState(() => session.get() !== null)
  const qc = useQueryClient()

  const logout = useCallback(() => {
    session.clear()
    setMe(null)
    qc.clear()
  }, [qc])

  const refresh = useCallback(async () => {
    setMe(await api.get<Me>('/me'))
  }, [])

  useEffect(() => {
    session.onUnauthorized(logout)
    if (!session.get()) return
    api
      .get<Me>('/me')
      .then(setMe)
      .catch(logout)
      .finally(() => setLoading(false))
  }, [logout])

  const login = useCallback(async (email: string, password: string) => {
    const r = await api.post<{ token: string; user: Me }>('/auth/login', { email, password })
    session.set(r.token)
    setMe(r.user)
  }, [])

  const signup = useCallback(async (data: { company: string; name: string; email: string; password: string }) => {
    const r = await api.post<{ token: string; user: Me }>('/auth/signup', data)
    session.set(r.token)
    setMe(r.user)
  }, [])

  const value = useMemo<AuthState>(
    () => ({
      me,
      loading,
      login,
      signup,
      logout,
      refresh,
      can: {
        write: !!me && me.role !== 'viewer',
        manage: !!me && (me.role === 'owner' || me.role === 'admin'),
      },
    }),
    [me, loading, login, signup, logout, refresh],
  )
  return <AuthContext value={value}>{children}</AuthContext>
}

export function useAuth(): AuthState {
  const ctx = use(AuthContext)
  if (!ctx) throw new Error('useAuth fuera de AuthProvider')
  return ctx
}
