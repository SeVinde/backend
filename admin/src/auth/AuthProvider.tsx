import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import * as adminApi from '../api/admin'
import { ApiError, LOGOUT_EVENT, tokenStore } from '../api/client'
import type { UserPrivate } from '../api/types'
import { AuthContext, NOT_ADMIN_MESSAGE, type AuthState, type AuthStatus } from './context'

export function AuthProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient()
  const [user, setUser] = useState<UserPrivate | null>(null)
  const [status, setStatus] = useState<AuthStatus>(() => (tokenStore.getAccess() ? 'loading' : 'anonymous'))

  // Restaurează sesiunea la pornire.
  useEffect(() => {
    if (!tokenStore.getAccess()) return
    let cancelled = false
    adminApi
      .me()
      .then((u) => {
        if (cancelled) return
        if (u.role !== 'admin') {
          tokenStore.clear()
          setUser(null)
          setStatus('anonymous')
          return
        }
        setUser(u)
        setStatus('authenticated')
      })
      .catch(() => {
        if (cancelled) return
        tokenStore.clear()
        setStatus('anonymous')
      })
    return () => {
      cancelled = true
    }
  }, [])

  // Refresh-ul a eșuat → deconectare.
  useEffect(() => {
    const onLogout = () => {
      setUser(null)
      setStatus('anonymous')
      queryClient.clear()
    }
    window.addEventListener(LOGOUT_EVENT, onLogout)
    return () => window.removeEventListener(LOGOUT_EVENT, onLogout)
  }, [queryClient])

  const login = useCallback(async (email: string, password: string) => {
    const res = await adminApi.login(email.trim().toLowerCase(), password)
    if (res.user?.role !== 'admin') {
      tokenStore.clear()
      // Revocăm sesiunea creată pentru contul fără drepturi de administrator.
      void adminApi.revokeSession(res.access_token, res.refresh_token).catch(() => undefined)
      throw new ApiError(403, 'not_admin', NOT_ADMIN_MESSAGE)
    }
    tokenStore.set(res.access_token, res.refresh_token)
    setUser(res.user)
    setStatus('authenticated')
    return res.user
  }, [])

  const logout = useCallback(async () => {
    try {
      await adminApi.logout()
    } catch {
      /* tokenurile sunt șterse oricum */
    }
    setUser(null)
    setStatus('anonymous')
    queryClient.clear()
  }, [queryClient])

  const value = useMemo<AuthState>(() => ({ user, status, login, logout }), [user, status, login, logout])
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
