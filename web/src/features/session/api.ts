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
