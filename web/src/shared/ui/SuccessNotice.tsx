import { useEffect, useEffectEvent } from 'react'
import { CheckIcon } from './icons'

export function SuccessNotice({ children, className = '', onDismiss }: {
  children: string
  className?: string
  onDismiss: () => void
}) {
  const dismiss = useEffectEvent(onDismiss)
  useEffect(() => {
    const timer = window.setTimeout(() => dismiss(), 4000)
    return () => window.clearTimeout(timer)
  }, [children])

  return (
    <p role="status" className={`planly-notice flex items-start gap-2 rounded-xl border border-[var(--color-border)] bg-[var(--color-accent-soft)] p-3 text-sm text-[var(--color-accent-strong)] ${className}`}>
      <span key={children} className="planly-completion-success mt-0.5 shrink-0" aria-hidden="true"><CheckIcon className="size-4" /></span>
      <span className="min-w-0 break-words">{children}</span>
    </p>
  )
}
