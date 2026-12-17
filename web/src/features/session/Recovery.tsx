import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { ApiError } from '../../shared/api/client'
import { requestEmailVerification, requestPasswordReset, resetPassword, verifyResetCode } from './api'
import { useSession } from './session-context'
import type { RegistrationChallenge } from './types'
import { VerificationForm } from './VerificationForm'

function sendError(error: unknown) {
  if (error instanceof ApiError) {
    switch (error.status) {
      case 404: return 'Сервер пока не поддерживает эту функцию.'
      case 422: return 'Проверьте адрес электронной почты.'
      case 429: return 'Слишком много запросов. Попробуйте позже.'
      case 503: return 'Почта временно недоступна. Попробуйте позже.'
    }
  }
  return 'Не удалось запросить код. Проверьте соединение и попробуйте ещё раз.'
}

function FormError({ message }: { message: string }) {
  return message ? <p role="alert" className="rounded-lg bg-[var(--color-danger-soft)] p-3 text-sm text-[var(--color-danger)]">{message}</p> : null
}

export function PasswordRecovery() {
  const [email, setEmail] = useState('')
  const [challenge, setChallenge] = useState<RegistrationChallenge>()
  const [grant, setGrant] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function start(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy) return
    setBusy(true)
    setError('')
    try {
      setChallenge(await requestPasswordReset(email.trim()))
    } catch (e) {
      setError(sendError(e))
    } finally {
      setBusy(false)
    }
  }

  return <>
    {grant ? (
      <NewPassword grant={grant} onRestart={() => { setGrant(''); setChallenge(undefined) }} />
    ) : challenge ? (
      <VerificationForm purpose="reset" email={email.trim()} initial={challenge}
        onVerify={async proof => setGrant((await verifyResetCode(proof)).grant)}
        onResend={() => requestPasswordReset(email.trim())} onEdit={() => setChallenge(undefined)} />
    ) : (
      <form className="mt-6 space-y-5" onSubmit={start} aria-busy={busy}>
        <h1 className="text-2xl font-semibold sm:text-3xl">Сброс пароля</h1>
        <p className="text-[var(--color-muted)]">Введите почту, которую вы подтвердили в Planly. На неё придёт шестизначный код.</p>
        <div>
          <label htmlFor="reset-email" className="text-sm font-medium">Электронная почта</label>
          <input id="reset-email" className="planly-input mt-2" required type="email" autoComplete="email"
            autoCapitalize="none" maxLength={254} value={email} disabled={busy}
            onChange={event => { setEmail(event.target.value); setError('') }} />
        </div>
        <FormError message={error} />
        <button type="submit" className="planly-button-primary w-full" disabled={busy}>
          {busy ? 'Запрашиваем код…' : 'Получить код'}
        </button>
      </form>
    )}
    <Link to="/login" replace className="mt-3 inline-flex min-h-12 w-full items-center justify-center rounded-md text-sm font-semibold text-[var(--color-accent-strong)]">
      Вернуться ко входу
    </Link>
  </>
}

function NewPassword({ grant, onRestart }: { grant: string; onRestart: () => void }) {
  const navigate = useNavigate()
  const [error, setError] = useState('')
  const [expired, setExpired] = useState(false)
  const [busy, setBusy] = useState(false)

  async function finish(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy || expired) return
    const values = new FormData(event.currentTarget)
    const password = String(values.get('password'))
    if ([...password].length < 8 || [...password].length > 128) {
      setError('Пароль должен содержать от 8 до 128 символов.')
      return
    }
    if (password !== values.get('repeat')) {
      setError('Пароли не совпадают. Введите их ещё раз.')
      return
    }
    setBusy(true)
    setError('')
    try {
      await resetPassword(grant, password)
      void navigate('/login', { replace: true, state: { passwordReset: true } })
    } catch (e) {
      if (e instanceof ApiError && e.status === 410) {
        setExpired(true)
        setError('Время для смены пароля истекло. Запросите новый код.')
      } else {
        setError('Не удалось изменить пароль. Проверьте соединение и попробуйте ещё раз.')
      }
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="mt-6 space-y-5" onSubmit={finish} aria-busy={busy}>
      <h1 className="text-2xl font-semibold sm:text-3xl">Новый пароль</h1>
      <p className="text-sm text-[var(--color-muted)]">От 8 до 128 символов. После смены пароля потребуется снова войти на всех устройствах.</p>
      {!expired && <>
        <label className="block text-sm font-medium">Новый пароль
          <input name="password" type="password" autoComplete="new-password" className="planly-input mt-2" required disabled={busy} onChange={() => setError('')} />
        </label>
        <label className="block text-sm font-medium">Повторите пароль
          <input name="repeat" type="password" autoComplete="new-password" className="planly-input mt-2" required disabled={busy} onChange={() => setError('')} />
        </label>
      </>}
      <FormError message={error} />
      {expired ? <button type="button" className="planly-button-primary w-full" onClick={onRestart}>Запросить новый код</button>
        : <button type="submit" className="planly-button-primary w-full" disabled={busy}>{busy ? 'Сохраняем…' : 'Сохранить пароль'}</button>}
    </form>
  )
}

interface EmailVerificationProps {
  email: string
  csrfToken: string
  onAuthenticationRequired: () => void
}

export function EmailVerification({ email, csrfToken, onAuthenticationRequired }: EmailVerificationProps) {
  const { confirmEmail } = useSession()
  const [challenge, setChallenge] = useState<RegistrationChallenge>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function start() {
    if (busy) return
    setBusy(true)
    setError('')
    try {
      setChallenge(await requestEmailVerification(csrfToken))
    } catch (e) {
      if (e instanceof ApiError && (e.status === 401 || e.status === 410)) onAuthenticationRequired()
      else setError(sendError(e))
    } finally {
      setBusy(false)
    }
  }

  return <section className="planly-card mt-6 space-y-3 p-5 sm:p-6">
    {challenge ? (
      <VerificationForm purpose="profile" email={email} initial={challenge} onAuthenticationRequired={onAuthenticationRequired}
        onVerify={confirmEmail} onResend={() => requestEmailVerification(csrfToken)} onEdit={() => setChallenge(undefined)} />
    ) : <>
      <h2 className="text-lg font-semibold">Восстановление пароля</h2>
      <p className="text-sm text-[var(--color-muted)]">Подтвердите адрес <strong className="break-all text-[var(--color-ink)]">{email}</strong>, чтобы вернуть доступ, если забудете пароль.</p>
      <FormError message={error} />
      <button type="button" className="planly-button-secondary w-full sm:w-auto" disabled={busy} onClick={() => void start()}>
        {busy ? 'Отправляем код…' : 'Подтвердить почту'}
      </button>
    </>}
  </section>
}
