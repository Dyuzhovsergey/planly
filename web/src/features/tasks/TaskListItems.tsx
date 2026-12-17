import { taskColorClass } from './task-colors'
import { useCalendarPreferences } from '../../shared/calendar/preferences'
import { CheckIcon, ClockIcon, TrashIcon } from '../../shared/ui/icons'
import { formatTaskSchedule } from './date-time'
import { TaskCompletionControl } from './TaskCompletionControl'
import type { Task } from './types'

interface TaskListItemsProps {
  tasks: Task[]
  timeZone: string
  csrfToken: string
  onAuthenticationRequired: () => void
  onEditTask: (task: Task) => void
  onTaskUpdated: (task: Task) => void
  onDeleteTask: (task: Task) => void
  ariaLabel: string
}

const repetitionForm = new Intl.PluralRules('ru')
const repetitionLabels = { one: 'повторение', few: 'повторения' }

function agendaGroups(tasks: Task[]) {
  const groups = new Map<string, { first: Task; following: Task[] }>()
  for (const task of tasks) {
    const key = task.recurrence ? `series:${task.recurrence.seriesId}` : `task:${task.id}`
    const group = groups.get(key)
    if (group) group.following.push(task)
    else groups.set(key, { first: task, following: [] })
  }
  return [...groups].slice(0, 8)
}

export function TaskListItems({
  tasks,
  timeZone,
  csrfToken,
  onAuthenticationRequired,
  onEditTask,
  onTaskUpdated,
  onDeleteTask,
  ariaLabel,
}: TaskListItemsProps) {
  const { timeFormat } = useCalendarPreferences()

  return (
    <ul className="space-y-2" aria-label={ariaLabel}>
      {agendaGroups(tasks).map(([key, { first: task, following }]) => {
        const Icon = task.completed ? CheckIcon : ClockIcon
        const plural = repetitionForm.select(following.length)
        const repetitionLabel = plural === 'one' || plural === 'few' ? repetitionLabels[plural] : 'повторений'
        return (
          <li className="rounded-2xl border border-transparent p-1 transition-colors hover:border-[var(--color-border)] hover:bg-[var(--color-surface-muted)]" key={key}>
            <button
              className="group flex min-h-14 w-full cursor-pointer items-start gap-3 rounded-xl px-3 py-3 text-left transition-colors hover:bg-[var(--color-surface)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] disabled:cursor-default disabled:opacity-60"
              type="button"
              onClick={() => onEditTask(task)}
              aria-label={`Редактировать задачу ${task.title}`}
            >
              <span className={`mt-0.5 grid size-9 shrink-0 place-items-center rounded-xl ${task.color && task.color !== 'orange'
                ? `planly-task-tinted-icon ${taskColorClass(task.color)}`
                : 'bg-[var(--color-accent-soft)] text-[var(--color-accent-strong)]'}`}>
                <Icon className="size-4" />
              </span>
              <span className="min-w-0">
                <span className={`block break-words text-sm font-semibold text-[var(--color-ink)] ${task.completed ? 'line-through' : ''}`}>
                  {task.title}
                </span>
                <span className="mt-1 block text-xs leading-5 text-[var(--color-muted)]">
                  {task.recurrence ? 'Ближайшее · ' : ''}{formatTaskSchedule(task.schedule, timeZone, timeFormat)}
                </span>
              </span>
            </button>
            <div className="grid gap-2 px-3 pb-2 sm:grid-cols-2">
              <TaskCompletionControl
                key={task.id}
                task={task}
                csrfToken={csrfToken}
                onAuthenticationRequired={onAuthenticationRequired}
                onUpdated={onTaskUpdated}
              />
              <button
                className="planly-button-secondary w-full text-sm text-[var(--color-danger)]"
                type="button"
                aria-label={`Удалить задачу ${task.title}`}
                onClick={() => onDeleteTask(task)}
              >
                <TrashIcon className="size-4" />
                Удалить
              </button>
            </div>
            {following.length > 0 && <details className="mx-3 mb-2 border-t border-[var(--color-border)]">
              <summary className="min-h-11 cursor-pointer rounded-md py-3 text-sm text-[var(--color-accent-strong)] focus-visible:outline-2 focus-visible:outline-[var(--color-focus)]">
                Ещё {following.length} {repetitionLabel}
              </summary>
              <ul className="divide-y divide-[var(--color-border)]">
                {following.map(occurrence => {
                  const schedule = formatTaskSchedule(occurrence.schedule, timeZone, timeFormat)
                  return <li key={occurrence.id}>
                    <button type="button" onClick={() => onEditTask(occurrence)}
                      aria-label={`${occurrence.title} · ${schedule}`}
                      className="min-h-11 w-full cursor-pointer rounded-md px-2 py-2 text-left text-sm hover:bg-[var(--color-surface)] focus-visible:outline-2 focus-visible:outline-[var(--color-focus)]">
                      {schedule}
                      {occurrence.title !== task.title && <span className="block break-words text-xs text-[var(--color-muted)]">{occurrence.title}</span>}
                    </button>
                  </li>
                })}
              </ul>
            </details>}
          </li>
        )
      })}
    </ul>
  )
}
