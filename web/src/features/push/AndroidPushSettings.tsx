import { useEffect, useState } from 'react'
import { deactivatePush, nativePush, registerPush } from './android-push'

export function AndroidPushSettings({ owner, csrf }: { owner: string; csrf?: string }) {
  const [available, setAvailable] = useState<boolean>()
  const [enabled, setEnabled] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  const push = nativePush()

  useEffect(() => {
    if (!push) return
    let cancelled = false
    const refresh = () => {
      void push.status().then(status => {
        if (cancelled) return
        setAvailable(status.available)
        setEnabled(status.allowed && status.enabled)
      }).catch(() => { if (!cancelled) setAvailable(false) })
    }
    refresh()
    window.addEventListener('focus', refresh)
    return () => {
      cancelled = true
      window.removeEventListener('focus', refresh)
    }
  }, [push])

  async function toggle() {
    if (!push || !csrf || busy) return
    setBusy(true)
    setError(undefined)
    try {
      if (enabled) {
        setEnabled(false)
        await deactivatePush(csrf)
      } else {
        const permission = await push.requestPermission()
        if (!permission.allowed) {
          setError('Разрешите уведомления Planly в настройках Android.')
          return
        }
        await registerPush(owner, csrf)
        setEnabled(true)
      }
    } catch {
      setError(enabled
        ? 'Уведомления отключены на телефоне. С сервером связаться не удалось.'
        : 'Не удалось включить уведомления. Проверьте соединение и повторите попытку.')
    } finally {
      setBusy(false)
    }
  }

  if (!push || available === undefined) return null
  return <section className="planly-card mt-6 space-y-3 p-5 sm:p-6" aria-labelledby="android-push-heading">
    <h2 className="text-lg font-semibold" id="android-push-heading">Уведомления Android</h2>
    <p className="text-sm text-[var(--color-muted)]">{available
      ? 'Мероприятия — по выбранному интервалу. Дни рождения — за 5 дней в 09:00 по часовому поясу профиля.'
      : 'В этой сборке доставка через Firebase ещё не настроена.'}</p>
    {available && <button type="button" className="planly-button-secondary" disabled={busy || !csrf}
      aria-pressed={enabled} onClick={() => void toggle()}>
      {enabled ? 'Отключить уведомления' : 'Включить уведомления'}
    </button>}
    {error && <p className="text-sm text-[var(--color-danger)]" role="alert">{error}</p>}
  </section>
}
