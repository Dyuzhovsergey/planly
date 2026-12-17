import { isAndroidApp } from '../../shared/android'
import { request } from '../../shared/api/client'

interface PushStatus { available: boolean; allowed: boolean; enabled: boolean }

interface NativePush {
  status(): Promise<PushStatus>
  requestPermission(): Promise<{ allowed: boolean }>
  token(): Promise<{ token: string }>
  activate(options: { owner: string }): Promise<void>
  deactivate(): Promise<void>
  consumeOpenDate(): Promise<{ date?: string }>
}

export function nativePush() {
  if (!isAndroidApp()) return undefined
  return (window as Window & { Capacitor?: { Plugins?: { PlanlyPush?: NativePush } } })
    .Capacitor?.Plugins?.PlanlyPush
}

let configurationVersion = 0

export async function registerPush(owner: string, csrfToken: string, signal?: AbortSignal) {
  const push = nativePush()
  if (!push) return
  const version = configurationVersion
  const { token } = await push.token()
  if (version !== configurationVersion || signal?.aborted) return
  await request<void>('/me/push-device', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
    body: JSON.stringify({ token }),
    signal,
  })
  if (version === configurationVersion && !signal?.aborted) await push.activate({ owner })
}

export async function deactivatePush(csrfToken?: string) {
  configurationVersion++
  const push = nativePush()
  if (!push) return
  await push.deactivate()
  if (csrfToken) await request<void>('/me/push-device', {
    method: 'DELETE', headers: { 'X-CSRF-Token': csrfToken },
  })
}
