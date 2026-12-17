import { type FormEvent, useEffect, useRef, useState } from 'react'

import { ApiError } from '../../shared/api/client'
import { browserTimeZoneAdapter } from './time-zone'
import type { RegistrationChallenge, RegistrationProof } from './types'
import { startRegistration } from './api'
import { VerificationForm } from './VerificationForm'

interface RegistrationFormProps {
  onRegister: (input: RegistrationProof) => Promise<void>
}

interface FieldErrors {
  username?: string
  email?: string
  password?: string
}

function passwordLengthError(value: string) {
  // Match Go's rune count, including characters represented by a UTF-16 pair.
  const length = [...value].length
  if (length === 0) return 'Введите пароль.'
  if (length < 8) return 'Пароль слишком короткий. Введите не менее 8 символов.'
  if (length > 128) return 'Пароль слишком длинный. Введите не более 128 символов.'
}

export function RegistrationForm({ onRegister }: RegistrationFormProps) {
  const [challenge, setChallenge] = useState<RegistrationChallenge | null>(null)
  const [username, setUsername] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({})
  const [formError, setFormError] = useState<string | null>(null)
  const [fieldToFocus, setFieldToFocus] = useState<keyof FieldErrors | null>(null)
  const usernameInput = useRef<HTMLInputElement>(null)
  const emailInput = useRef<HTMLInputElement>(null)
  const passwordInput = useRef<HTMLInputElement>(null)

  useEffect(() => {
    if (isSubmitting) {
      return
    }
    if (fieldToFocus === 'username') {
      usernameInput.current?.focus()
    } else if (fieldToFocus === 'email') {
      emailInput.current?.focus()
    } else if (fieldToFocus === 'password') {
      passwordInput.current?.focus()
    }
  }, [fieldToFocus, isSubmitting])

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (isSubmitting) {
      return
    }

    setFormError(null)
    setFieldToFocus(null)
    const passwordError = passwordLengthError(password)
    if (passwordError) {
      setFieldErrors(current => ({ ...current, password: passwordError }))
      passwordInput.current?.focus()
      return
    }

    setIsSubmitting(true)
    setFieldErrors({})

    try {
      const pending = await startRegistration({
        username,
        email,
        password,
        timeZone: browserTimeZoneAdapter.getCurrentTimeZone(),
      })
      setChallenge(pending)
      setPassword('')
      setShowPassword(false)
    } catch (error: unknown) {
      if (
        error instanceof ApiError &&
        error.problem?.code === 'username_already_registered'
      ) {
        setFieldErrors({ username: 'Этот логин уже занят.' })
        setFieldToFocus('username')
      } else if (
        error instanceof ApiError &&
        error.problem?.code === 'email_already_registered'
      ) {
        setFieldErrors({ email: 'Пользователь с таким email уже зарегистрирован.' })
        setFieldToFocus('email')
      } else if (
        error instanceof ApiError &&
        error.problem?.code === 'validation_failed'
      ) {
        const errors = error.problem.errors ?? {}
        const nextErrors = {
          username: errors.username?.[0],
          email: errors.email?.[0],
          password: errors.password?.length ? 'Пароль должен содержать от 8 до 128 символов.' : undefined,
        }
        setFieldErrors(nextErrors)
        if (nextErrors.username) {
          setFieldToFocus('username')
        } else if (nextErrors.email) {
          setFieldToFocus('email')
        } else if (nextErrors.password) {
          setFieldToFocus('password')
        } else if (errors.timeZone) {
          setFormError(
            'Не удалось определить параметры устройства. Повторите попытку.',
          )
        }
      } else if (error instanceof ApiError && error.status === 429) {
        setFormError('Слишком много запросов. Подождите минуту и попробуйте снова. Если лимит исчерпан, попробуйте позже.')
      } else if (error instanceof ApiError && error.status === 503) {
        setFormError('Не удалось отправить письмо. Проверьте адрес или попробуйте позже.')
      } else if (error instanceof ApiError && error.status === 404) {
        setFormError('Сервер пока не поддерживает подтверждение почты. Попробуйте позже.')
      } else {
        setFormError(
          'Не удалось создать аккаунт. Проверьте соединение и повторите попытку.',
        )
      }
    } finally {
      setIsSubmitting(false)
    }
  }

  if (challenge) {
    return (
      <VerificationForm
        initial={challenge}
        email={email.trim()}
        onVerify={onRegister}
        onEdit={() => {
          setChallenge(null)
          setFieldToFocus('email')
        }}
      />
    )
  }

  return (
    <>
    <h1 className="mt-6 text-3xl font-semibold text-[var(--color-ink)]">Создайте аккаунт</h1>
    <form
      className="mt-6 space-y-5"
      noValidate
      onSubmit={handleSubmit}
      aria-busy={isSubmitting}
    >
      <div>
        <label
          className="block text-sm font-medium text-[var(--color-ink)]"
          htmlFor="registration-username"
        >
          Логин
        </label>
        <input
          ref={usernameInput}
          className="planly-input mt-2"
          id="registration-username"
          name="username"
          type="text"
          autoComplete="username"
          minLength={3}
          maxLength={32}
          required
          disabled={isSubmitting}
          value={username}
          aria-invalid={Boolean(fieldErrors.username)}
          aria-describedby={fieldErrors.username ? 'registration-username-error' : 'registration-username-help'}
          onChange={(event) => setUsername(event.target.value)}
        />
        <p className="mt-2 text-sm text-[var(--color-muted)]" id="registration-username-help">
          3–32 символа: латинские буквы, цифры, точка, дефис или подчёркивание.
        </p>
        {fieldErrors.username && (
          <p
            className="mt-2 text-sm text-[var(--color-danger)]"
            id="registration-username-error"
            role="alert"
          >
            {fieldErrors.username}
          </p>
        )}
      </div>

      <div>
        <label
          className="block text-sm font-medium text-[var(--color-ink)]"
          htmlFor="registration-email"
        >
          Email
        </label>
        <input
          ref={emailInput}
          className="planly-input mt-2"
          id="registration-email"
          name="email"
          type="email"
          autoComplete="email"
          inputMode="email"
          required
          disabled={isSubmitting}
          value={email}
          aria-invalid={Boolean(fieldErrors.email)}
          aria-describedby={fieldErrors.email ? 'registration-email-error' : 'registration-email-help'}
          onChange={(event) => setEmail(event.target.value)}
        />
        <p id="registration-email-help" className="mt-2 text-sm text-[var(--color-muted)]">
          На этот адрес придёт код подтверждения.
        </p>
        {fieldErrors.email && (
          <p
            className="mt-2 text-sm text-[var(--color-danger)]"
            id="registration-email-error"
            role="alert"
          >
            {fieldErrors.email}
          </p>
        )}
      </div>

      <div>
        <div className="flex items-center justify-between gap-4">
          <label
            className="block text-sm font-medium text-[var(--color-ink)]"
            htmlFor="registration-password"
          >
            Пароль
          </label>
          <button
            className="min-h-11 cursor-pointer rounded-md px-2 text-sm font-semibold text-[var(--color-accent-strong)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] disabled:cursor-not-allowed disabled:opacity-50"
            type="button"
            disabled={isSubmitting}
            aria-controls="registration-password"
            onClick={() => setShowPassword((current) => !current)}
          >
            {showPassword ? 'Скрыть пароль' : 'Показать пароль'}
          </button>
        </div>
        <input
          ref={passwordInput}
          className="planly-input mt-2"
          id="registration-password"
          name="password"
          type={showPassword ? 'text' : 'password'}
          autoComplete="new-password"
          required
          disabled={isSubmitting}
          value={password}
          aria-invalid={Boolean(fieldErrors.password)}
          aria-describedby={fieldErrors.password ? 'registration-password-error' : 'registration-password-help'}
          onChange={(event) => {
            const value = event.target.value
            setPassword(value)
            setFieldErrors(current => ({ ...current, password: passwordLengthError(value) }))
          }}
        />
        {fieldErrors.password ? (
          <p
            className="mt-2 text-sm text-[var(--color-danger)]"
            id="registration-password-error"
            role="alert"
          >
            {fieldErrors.password}
          </p>
        ) : (
          <p className="mt-2 text-sm text-[var(--color-muted)]" id="registration-password-help">
            От 8 до 128 символов.
          </p>
        )}
      </div>

      {formError && (
        <p className="rounded-lg bg-[var(--color-danger-soft)] p-3 text-sm text-[var(--color-danger)]" role="alert">
          {formError}
        </p>
      )}

      <button
        className="planly-button-primary w-full"
        type="submit"
        disabled={isSubmitting}
      >
        {isSubmitting ? 'Отправляем код…' : 'Создать аккаунт'}
      </button>
    </form>
    </>
  )
}
