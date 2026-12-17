import { useEffect, useEffectEvent } from 'react'
import { useNavigate } from 'react-router'
import { useSession } from '../session/session-context'
import { deactivatePush, nativePush, registerPush } from './android-push'

export function AndroidPushSession() {
  const { state } = useSession()
  const navigate = useNavigate()
  const openDate = useEffectEvent((date: string) => {
    void navigate(`/app?view=day&date=${encodeURIComponent(date)}`)
  })
  const owner = state.status === 'authenticated' ? state.user.id : null
  const csrf = state.status === 'authenticated' ? state.csrfToken : null

  useEffect(() => {
    const push = nativePush()
    if (!push) return
    if (state.status === 'anonymous') {
      void deactivatePush().catch(() => undefined)
      return
    }
    if (!owner || !csrf) return

    const controller = new AbortController()
    let syncing = false
    async function sync() {
      if (!push || !owner || !csrf || syncing || document.hidden) return
      syncing = true
      try {
        const { date } = await push.consumeOpenDate()
        if (date && !controller.signal.aborted) {
          openDate(date)
        }
        const status = await push.status()
        if (!controller.signal.aborted && status.available && status.allowed && status.enabled) {
          await registerPush(owner, csrf, controller.signal)
        }
      } catch {
        // The next foreground sync retries; user-initiated activation reports errors in Settings.
      } finally {
        syncing = false
      }
    }

    void sync()
    document.addEventListener('visibilitychange', sync)
    window.addEventListener('focus', sync)
    window.addEventListener('online', sync)
    return () => {
      controller.abort()
      document.removeEventListener('visibilitychange', sync)
      window.removeEventListener('focus', sync)
      window.removeEventListener('online', sync)
    }
  }, [csrf, owner, state.status])

  return null
}
