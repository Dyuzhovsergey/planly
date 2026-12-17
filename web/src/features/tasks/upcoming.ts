import { Temporal } from 'temporal-polyfill'
import type { Task } from './types'

/** Calendar dates follow the account zone rather than the device zone. */
export function upcomingDate(timeZone: string, now: number): string {
  return Temporal.Instant.fromEpochMilliseconds(now).toZonedDateTimeISO(timeZone).toPlainDate().toString()
}

export function taskIsUpcoming(task: Task, today: string, now: number): boolean {
  return !task.completed && (task.schedule.type === 'allDay'
    ? task.schedule.date >= today
    : Date.parse(task.schedule.at) >= now)
}
