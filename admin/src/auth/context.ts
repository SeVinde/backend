import { createContext, useContext } from 'react'
import type { UserPrivate } from '../api/types'

export type AuthStatus = 'loading' | 'authenticated' | 'anonymous'

export interface AuthState {
  user: UserPrivate | null
  status: AuthStatus
  login: (email: string, password: string) => Promise<UserPrivate>
  logout: () => Promise<void>
}

export const AuthContext = createContext<AuthState | null>(null)

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth trebuie folosit în <AuthProvider>')
  return ctx
}

export const NOT_ADMIN_MESSAGE = 'Acest cont nu are drepturi de administrator'
