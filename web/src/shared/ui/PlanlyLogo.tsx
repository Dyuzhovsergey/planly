import { Link } from 'react-router'

type PlanlyLogoProps = {
  compact?: boolean
  showTagline?: boolean
  calendarLink?: boolean
}

export function PlanlyLogo({ compact = false, showTagline = false, calendarLink = false }: PlanlyLogoProps) {
  const content = (
    <>
      <img
        alt=""
        aria-hidden="true"
        className={compact ? 'h-9 w-auto' : 'h-10 w-auto'}
        height={compact ? 36 : 40}
        src="/planly-logo.svg"
        width={compact ? 64 : 72}
      />
      <div>
        <p className={compact ? 'font-extrabold tracking-[0.06em]' : 'text-lg font-extrabold tracking-[0.06em]'}>PLANLY</p>
        {showTagline && <p className="text-xs text-[var(--color-muted)]">Ваш день в порядке</p>}
      </div>
    </>
  )

  if (calendarLink) {
    return (
      <Link to="/app" aria-label="Planly — календарь"
        className="flex min-h-12 w-fit items-center gap-3 rounded-lg hover:text-[var(--color-accent-strong)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]">
        {content}
      </Link>
    )
  }

  return (
    <div className="flex items-center gap-3">{content}</div>
  )
}
