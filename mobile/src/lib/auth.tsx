import { createContext, use, useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { api, endSession, refreshSession, session, type AuthResponse, type MfaChallenge } from './api'
import { setCurrency } from './format'
import type { Me } from './types'

interface AuthState {
  me: Me | null
  ready: boolean
  /** Devuelve el desafío si la cuenta pide verificación en dos pasos. */
  login: (email: string, password: string) => Promise<MfaChallenge | null>
  verifyMfa: (body: { mfa_token: string; code?: string; recovery_code?: string }) => Promise<void>
  refresh: () => Promise<void>
  logout: () => Promise<void>
  canWrite: boolean
}

const Ctx = createContext<AuthState | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const qc = useQueryClient()
  const [me, setMe] = useState<Me | null>(null)
  const [ready, setReady] = useState(false)

  const logout = useCallback(async () => {
    await endSession()
    setMe(null)
    qc.clear()
  }, [qc])

  useEffect(() => {
    session.onUnauthorized(() => void logout())
    session
      .load()
      .then(async (rt) => {
        // Al abrir la app solo hay refresh token: se cambia por un access token nuevo.
        if (!rt || !(await refreshSession())) return session.clear()
        const m = await api.get<Me>('/me')
        setCurrency(m.currency)
        setMe(m)
      })
      .catch(() => logout())
      .finally(() => setReady(true))
  }, [logout])

  const start = useCallback(async (r: AuthResponse) => {
    await session.save(r)
    setCurrency(r.user.currency)
    setMe(r.user)
  }, [])

  const login = useCallback(
    async (email: string, password: string) => {
      const r = await api.login(email, password)
      if ('mfa_required' in r) return r
      await start(r)
      return null
    },
    [start],
  )

  const verifyMfa = useCallback(
    async (body: { mfa_token: string; code?: string; recovery_code?: string }) => {
      await start(await api.mfa(body))
    },
    [start],
  )

  const refresh = useCallback(async () => {
    setMe(await api.get<Me>('/me'))
  }, [])

  const value = useMemo(
    () => ({ me, ready, login, verifyMfa, refresh, logout, canWrite: !!me && me.role !== 'viewer' }),
    [me, ready, login, verifyMfa, refresh, logout],
  )
  return <Ctx value={value}>{children}</Ctx>
}

export function useAuth(): AuthState {
  const v = use(Ctx)
  if (!v) throw new Error('useAuth fuera de AuthProvider')
  return v
}
