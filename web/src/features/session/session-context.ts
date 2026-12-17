import { createContext, useContext } from 'react'

import type { AuthEnvelope, LoginCredentials, RegistrationProof, SessionState } from './types'

export interface SessionContextValue {
  state: SessionState
  retry: () => void
  login: (credentials: LoginCredentials) => Promise<void>
  register: (input: RegistrationProof) => Promise<void>
  confirmEmail: (proof: RegistrationProof) => Promise<void>
  confirmDeletion: (proof: RegistrationProof) => Promise<void>
  logout: () => Promise<void>
  saveAvatar: (change: import('../settings/avatar').AvatarChange) => Promise<AuthEnvelope>
  saveSettings: (changes: import('../settings/profile').ProfileUpdate) => Promise<AuthEnvelope>
}

export const SessionContext = createContext<SessionContextValue | null>(null)

export function useSession(): SessionContextValue {
  const context = useContext(SessionContext)
  if (!context) {
    throw new Error('useSession must be used inside SessionProvider')
  }
  return context
}
