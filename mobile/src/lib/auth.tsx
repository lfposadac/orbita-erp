import { createContext, use, useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { api, session } from './api'
import { setCurrency } from './format'
import type { Me } from './types'

interface AuthState {
  me: Me | null
  ready: boolean
  login: (email: string, password: string) => Promise<void>
  logout: () => Promise<void>
  canWrite: boolean
}

const Ctx = createContext<AuthState | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const qc = useQueryClient()
  const [me, setMe] = useState<Me | null>(null)
  const [ready, setReady] = useState(false)

  const logout = useCallback(async () => {
    await session.clear()
    setMe(null)
    qc.clear()
  }, [qc])

  useEffect(() => {
    session.onUnauthorized(() => void logout())
    session
      .load()
      .then((t) => (t ? api.get<Me>('/me').then((m) => { setCurrency(m.currency); setMe(m) }) : undefined))
      .catch(() => logout())
      .finally(() => setReady(true))
  }, [logout])

  const login = useCallback(async (email: string, password: string) => {
    const r = await api.post<{ token: string; user: Me }>('/auth/login', { email, password })
    await session.set(r.token)
    setCurrency(r.user.currency)
    setMe(r.user)
  }, [])

  const value = useMemo(
    () => ({ me, ready, login, logout, canWrite: !!me && me.role !== 'viewer' }),
    [me, ready, login, logout],
  )
  return <Ctx value={value}>{children}</Ctx>
}

export function useAuth(): AuthState {
  const v = use(Ctx)
  if (!v) throw new Error('useAuth fuera de AuthProvider')
  return v
}
