import { useState, type FormEvent } from 'react'

import { ApiError } from '../../shared/api/client'
import { requestDeletion } from '../session/api'
import { useSession } from '../session/session-context'
import type { RegistrationChallenge } from '../session/types'
import { VerificationForm } from '../session/VerificationForm'

export function AccountDeletion() {
  const { state, confirmDeletion, retry } = useSession()
  const [open, setOpen] = useState(false)
  const [password, setPassword] = useState('')
  const [challenge, setChallenge] = useState<RegistrationChallenge | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  if (state.status !== 'authenticated') return null

  async function sendCode(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy || !password || state.status !== 'authenticated') return
    setBusy(true)
    setError('')
    try {
      setChallenge(await requestDeletion(password, state.csrfToken))
      setPassword('')
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) return retry()
      switch (e instanceof ApiError && e.problem?.code) {
        case 'incorrect_password':
          setError('Неверный пароль. Проверьте ввод и попробуйте снова.')
          break
        case 'verification_rate_limited':
          setError('Код запрашивали недавно. Попробуйте позже.')
          break
        default:
          setError('Не удалось отправить код. Попробуйте ещё раз позже.')
      }
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="mt-8 space-y-3 border-t border-[var(--color-border)] pt-6" aria-labelledby="deletion-heading">
      <h2 className="text-lg font-semibold" id="deletion-heading">Удаление аккаунта</h2>
      {!state.user.emailVerified && (
        <p className="text-sm text-[var(--color-muted)]">Сначала подтвердите почту в настройках профиля.</p>
      )}
      {!open ? (
        <button type="button" className="planly-button-danger" disabled={!state.user.emailVerified}
          onClick={() => setOpen(true)}>Удалить аккаунт</button>
      ) : (
        <>
          <p className="text-sm leading-6">
            После подтверждения вы выйдете из Planly на всех устройствах. Уведомления и доступ Алисы отключатся.
          </p>
          <p className="text-sm leading-6">
            В течение <strong>30 дней</strong> вы сможете восстановить аккаунт при входе.
            Затем профиль, фото, задачи, мероприятия, дни рождения и заметки будут удалены без возможности восстановления.
          </p>
          {challenge ? (
            <VerificationForm purpose="deletion" initial={challenge} email={state.user.email}
              onAuthenticationRequired={retry} onEdit={() => setChallenge(null)}
              onVerify={confirmDeletion} />
          ) : (
            <form className="space-y-4" onSubmit={sendCode} aria-busy={busy}>
              <label className="block text-sm font-medium" htmlFor="deletion-password">Текущий пароль</label>
              <input id="deletion-password" type="password" className="planly-input" autoComplete="current-password"
                required disabled={busy} value={password} aria-invalid={Boolean(error)}
                onChange={event => { setPassword(event.target.value); setError('') }} />
              {error && <p className="planly-error" role="alert">{error}</p>}
              <div className="flex flex-wrap gap-3">
                <button type="submit" className="planly-button-primary" disabled={busy || !password}>
                  {busy ? 'Отправляем…' : 'Получить код на почту'}
                </button>
                <button type="button" className="planly-button-secondary" disabled={busy}
                  onClick={() => { setPassword(''); setError(''); setOpen(false) }}>Отмена</button>
              </div>
            </form>
          )}
        </>
      )}
    </section>
  )
}
