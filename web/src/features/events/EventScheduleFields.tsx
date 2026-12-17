import { useId, useState } from 'react'
import { Temporal } from 'temporal-polyfill'
import type { TimeFormat } from '../../shared/calendar/preferences'
import { DateTimeField } from '../../shared/ui/DateTimeField'
import { ChevronRightIcon } from '../../shared/ui/icons'
import type { EventDraft, EventErrors } from './event-utils'

type ScheduleField = 'start' | 'end' | 'startDate' | 'endDate'

interface Props {
  draft: Pick<EventDraft, ScheduleField | 'allDay'>
  errors: EventErrors
  timeZone: string
  timeFormat: TimeFormat
  disabled: boolean
  onChange: (field: ScheduleField, value: string) => void
}

function formatDraftDate(value: string) {
  try {
    return Temporal.PlainDate.from(value.slice(0, 10)).toLocaleString('ru-RU', {
      weekday: 'short', day: 'numeric', month: 'short', year: 'numeric',
    })
  } catch {
    return 'Выбрать дату'
  }
}

function formatDraftTime(value: string, timeFormat: TimeFormat) {
  const time = value.slice(11)
  if (!/^([01]\d|2[0-3]):[0-5]\d$/.test(time)) return 'Указать время'
  return Temporal.PlainTime.from(time).toLocaleString('ru-RU', {
    hour: '2-digit', minute: '2-digit', hour12: timeFormat === '12h',
  })
}

export function EventScheduleFields({ draft, errors, timeZone, timeFormat, disabled, onChange }: Props) {
  const [openField, setOpenField] = useState<ScheduleField | null>(null)
  const id = useId()
  const rows = [
    { name: draft.allDay ? 'startDate' : 'start', label: 'Начало' },
    { name: draft.allDay ? 'endDate' : 'end', label: 'Окончание' },
  ] as const

  function closeEditor(triggerId: string) {
    setOpenField(null)
    document.getElementById(triggerId)?.focus()
  }

  return <div className="divide-y divide-[var(--color-border)] rounded-xl border border-[var(--color-border)]">
    {rows.map(({ name, label }) => {
      const fieldId = `${id}-${name}`
      const open = openField === name
      const error = errors[name]
      const description = [`${fieldId}-date`]
      if (!draft.allDay) description.push(`${fieldId}-time`)
      if (error) description.push(`${fieldId}-error`)

      return <div key={name}>
        <button type="button" name={name} id={fieldId} disabled={disabled}
          aria-expanded={open} aria-controls={open ? `${fieldId}-editor` : undefined}
          aria-labelledby={`${fieldId}-label`}
          aria-describedby={description.join(' ')}
          aria-invalid={Boolean(error)}
          className="flex min-h-14 w-full cursor-pointer items-center justify-between gap-2 rounded-xl px-3 py-2 text-left aria-expanded:bg-[var(--color-surface-muted)] disabled:cursor-not-allowed disabled:opacity-60"
          onClick={() => setOpenField(open ? null : name)}>
          <span className="flex min-w-0 flex-1 items-baseline justify-between gap-x-3 gap-y-1">
            <span className="min-w-0">
              <span id={`${fieldId}-label`} className="block text-xs text-[var(--color-muted)]">{label}</span>
              <span id={`${fieldId}-date`} className="block text-sm font-medium">{formatDraftDate(draft[name])}</span>
            </span>
            {!draft.allDay && <span id={`${fieldId}-time`} className="shrink-0 self-end text-sm font-medium tabular-nums">
              {formatDraftTime(draft[name], timeFormat)}
            </span>}
          </span>
          <ChevronRightIcon className={`size-4 shrink-0 text-[var(--color-muted)] ${open ? 'rotate-90' : ''}`} />
        </button>
        {error && <p className="px-3 pb-2 text-sm text-[var(--color-danger)]" id={`${fieldId}-error`}>{error}</p>}
        {open && <div className="space-y-2 px-2 pb-2 pt-1" onKeyDown={(event) => {
          if (event.key === 'Escape' && !disabled) {
            event.preventDefault()
            event.stopPropagation()
            closeEditor(fieldId)
          }
        }}>
          <DateTimeField id={`${fieldId}-editor`} label={label} timed={!draft.allDay}
            timeZone={timeZone} value={draft[name]} disabled={disabled}
            invalid={Boolean(error)} describedBy={error ? `${fieldId}-error` : undefined}
            onChange={(value) => onChange(name, value)} />
          <button type="button" className="planly-button-secondary w-full" disabled={disabled}
            onClick={() => closeEditor(fieldId)}>Готово</button>
        </div>}
      </div>
    })}
  </div>
}
