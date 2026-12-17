import { request } from '../../shared/api/client'
import type { AuthEnvelope, LoginCredentials, RegistrationChallenge, RegistrationInput, RegistrationProof } from './types'

export function getCurrentUser(signal?: AbortSignal): Promise<AuthEnvelope> {
  return request<AuthEnvelope>('/me', { signal })
}

export function loginUser(credentials: LoginCredentials): Promise<AuthEnvelope> {
  return request<AuthEnvelope>('/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(credentials),
  })
}

function registrationRequest<T>(step: 'start' | 'resend' | 'verify', input: object): Promise<T> {
  return request<T>(`/auth/register/${step}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}

export const startRegistration = (input: RegistrationInput) =>
  registrationRequest<RegistrationChallenge>('start', input)

export const resendRegistration = (token: string) =>
  registrationRequest<RegistrationChallenge>('resend', { token })

export const verifyRegistration = (input: RegistrationProof) =>
  registrationRequest<AuthEnvelope>('verify', input)

export function logoutUser(csrfToken: string): Promise<void> {
  return request<void>('/auth/logout', {
    method: 'POST',
    headers: { 'X-CSRF-Token': csrfToken },
  })
}

export function updateCurrentUser(input: import('../settings/profile').ProfileUpdate, csrfToken: string): Promise<AuthEnvelope> {
  return request<AuthEnvelope>('/me', { method: 'PATCH', headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken }, body: JSON.stringify(input) })
}

export async function updateAvatar(change: import('../settings/avatar').AvatarChange, csrfToken: string): Promise<AuthEnvelope> {
  const headers = new Headers({ 'X-CSRF-Token': csrfToken })
  let body: BodyInit | undefined
  if (change.type === 'preset') { headers.set('Content-Type', 'application/json'); body = JSON.stringify({ presetId: change.presetId }) }
  if (change.type === 'upload') { headers.set('Content-Type', change.file.type); body = change.file }
  await request<void>('/me/avatar', { method: change.type === 'delete' ? 'DELETE' : 'PUT', headers, body })
  return getCurrentUser()
}

function accountRequest<T>(path: string, input: object, csrfToken?: string) {
  const headers = new Headers({ 'Content-Type': 'application/json' })
  if (csrfToken) headers.set('X-CSRF-Token', csrfToken)
  return request<T>(path, { method: 'POST', headers, body: JSON.stringify(input) })
}

export const requestPasswordReset = (email: string) =>
  accountRequest<RegistrationChallenge>('/auth/password-reset/start', { email })

export const verifyResetCode = (proof: RegistrationProof) =>
  accountRequest<{ grant: string }>('/auth/password-reset/verify', proof)

export const resetPassword = (grant: string, password: string) =>
  accountRequest<void>('/auth/password-reset/finish', { grant, password })

export const requestEmailVerification = (csrfToken: string) =>
  accountRequest<RegistrationChallenge>('/me/email-verification/start', {}, csrfToken)

export const verifyOwnEmail = (proof: RegistrationProof, csrfToken: string) =>
  accountRequest<void>('/me/email-verification/verify', proof, csrfToken)

export const requestDeletion = (password: string, csrfToken: string) =>
  accountRequest<RegistrationChallenge>('/me/deletion/start', { password }, csrfToken)

export const confirmAccountDeletion = (proof: RegistrationProof, csrfToken: string) =>
  accountRequest<{ deleteAt: string }>('/me/deletion/confirm', proof, csrfToken)
