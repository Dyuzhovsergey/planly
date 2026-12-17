import { useEffect, useRef, useState, type FormEvent } from 'react'

import { ApiError } from '../../shared/api/client'
import { resendRegistration } from './api'
import type { RegistrationChallenge, RegistrationProof } from './types'

interface VerificationFormProps {
  initial: RegistrationChallenge
  email: string
  onVerify: (proof: RegistrationProof) => Promise<void>
  onEdit: () => void
  purpose?: 'registration' | 'reset' | 'profile' | 'deletion'
  onResend?: (token: string) => Promise<RegistrationChallenge>
  onAuthenticationRequired?: () => void
}

function withDeadlines(challenge: RegistrationChallenge) {
  const now = Date.now()
  return {
    ...challenge,
    resendAt: now + challenge.resendAfter * 1000,
    expiresAt: now + challenge.expiresIn * 1000,
  }
}

export function VerificationForm({ initial, email, onVerify, onEdit, purpose = 'registration', onResend = resendRegistration, onAuthenticationRequired }: VerificationFormProps) {
  const deleting = purpose === 'deletion'
  const [challenge, setChallenge] = useState(() => withDeadlines(initial))
  const [now, setNow] = useState(Date.now)
  const [code, setCode] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState<'verify' | 'resend' | null>(null)
  const [expired, setExpired] = useState(false)
  const [restart, setRestart] = useState(false)
  const input = useRef<HTMLInputElement>(null)
  const seconds = Math.max(0, Math.ceil((challenge.resendAt - now) / 1000))
  const needsCode = expired || now >= challenge.expiresAt

  useEffect(() => {
    const updateTime = () => setNow(Date.now())
    const timer = window.setInterval(updateTime, 1000)
    document.addEventListener('visibilitychange', updateTime)
    return () => {
      window.clearInterval(timer)
      document.removeEventListener('visibilitychange', updateTime)
    }
  }, [])

  useEffect(() => {
    if (!busy && !needsCode && !restart) input.current?.focus()
  }, [busy, needsCode, restart])

  async function submit(action: 'verify' | 'resend') {
    if (busy || restart) return
    setBusy(action)
    setError('')
    try {
      if (action === 'verify') {
        await onVerify({ token: challenge.token, code })
      } else {
        setChallenge(withDeadlines(await onResend(challenge.token)))
        setNow(Date.now())
        setExpired(false)
        setCode('')
      }
    } catch (e) {
      if (e instanceof ApiError && e.status === 401 && onAuthenticationRequired) {
        onAuthenticationRequired()
        return
      }
      const problem = e instanceof ApiError ? e.problem?.code : undefined
      switch (problem) {
        case 'verification_code_invalid':
          setCode('')
          setError(purpose === 'reset'
            ? 'Код неверный или больше не действует. Проверьте последнее письмо или запросите новый код.'
            : 'Неверный код. Проверьте цифры в последнем письме.')
          break
        case 'verification_code_expired':
          setExpired(true)
          setCode('')
          break
        case 'registration_expired':
        case 'username_already_registered':
        case 'email_already_registered':
          setRestart(true)
          setError(problem === 'registration_expired'
            ? 'Эта регистрация больше не активна. Начните заново.'
            : 'Логин или почта уже заняты. Проверьте данные или войдите в аккаунт.')
          break
        case 'verification_rate_limited':
          setError('Достигнут лимит писем. Попробуйте позже.')
          break
        case 'verification_mail_unavailable':
          setError('Не удалось отправить письмо. Повторите попытку через минуту.')
          break
        default:
          setError('Проверьте соединение и попробуйте ещё раз.')
      }
    } finally {
      setBusy(null)
    }
  }

  function verify(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (code.length === 6 && !needsCode) void submit('verify')
  }

  return (
    <form className="mt-6 space-y-5" onSubmit={verify} aria-busy={busy !== null}>
      {deleting ? <h3 className="text-lg font-semibold">Подтвердите удаление</h3> : purpose === 'profile'
        ? <h2 className="text-lg font-semibold">Подтвердите почту</h2>
        : <h1 className="text-3xl font-semibold text-[var(--color-ink)]">{purpose === 'reset' ? 'Проверьте почту' : 'Подтвердите почту'}</h1>}
      <p className="text-[var(--color-muted)]" role="status">
        {purpose === 'reset' ? 'Если почта подтверждена в Planly, код придёт на '
          : challenge.token === initial.token ? 'Отправили код на ' : 'Отправили новый код на '}
        <strong className="break-all text-[var(--color-ink)]">{email}</strong>
      </p>
      <div>
        <label className="text-sm font-medium" htmlFor="verification-code">Код из письма</label>
        <input
          className="planly-input mt-2 text-center font-mono text-2xl tracking-[0.35em] tabular-nums"
          id="verification-code"
          ref={input}
          type="text"
          inputMode="numeric"
          autoComplete="one-time-code"
          enterKeyHint="done"
          value={code}
          required
          disabled={busy !== null || needsCode || restart}
          aria-describedby="code-help"
          aria-invalid={Boolean(error) || needsCode}
          onChange={event => {
            setCode(event.target.value.replace(/\D/g, '').slice(0, 6))
            setError('')
          }}
        />
        <p className="mt-2 text-sm text-[var(--color-muted)]" id="code-help">
          Введите 6 цифр. Код действует {challenge.expiresIn / 60} минут.
        </p>
      </div>
      {(error || needsCode) && (
        <p className="rounded-lg bg-[var(--color-danger-soft)] p-3 text-sm text-[var(--color-danger)]" role="alert">
          {error || 'Код больше не действует. Запросите новый.'}
        </p>
      )}
      <div className="space-y-2">
        {!restart && <>
          <button type="submit" className={deleting ? 'planly-button-danger w-full' : 'planly-button-primary w-full'} disabled={busy !== null || needsCode || code.length !== 6}>
            {busy === 'verify' ? 'Проверяем…' : deleting ? 'Подтвердить удаление' : 'Подтвердить'}
          </button>
          {deleting ? (
            <button type="button" className="planly-button-secondary w-full" disabled={busy !== null} onClick={onEdit}>
              Назад к вводу пароля
            </button>
          ) : <button className="planly-button-secondary w-full" type="button" disabled={busy !== null || seconds > 0} onClick={() => void submit('resend')}>
            {busy === 'resend' ? 'Отправляем код…' : seconds ? `Повторить через ${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}` : 'Отправить код повторно'}
          </button>}
        </>}
        {!deleting && <button type="button" className="min-h-11 w-full rounded-md font-semibold text-[var(--color-accent-strong)]" onClick={onEdit} disabled={busy !== null}>
          {purpose === 'profile' ? 'Отмена' : restart ? 'Начать заново' : 'Изменить почту'}
        </button>}
      </div>
    </form>
  )
}
