import { describe, expect, it } from 'vitest'
import { upcomingDate, taskIsUpcoming } from './upcoming'
import { eventIsPast } from '../events/event-utils'
import type { Task } from './types'
import type { PlanlyEvent } from '../events/types'

const now = Date.parse('2026-11-30T21:30:00Z')
const task = (schedule: Task['schedule'], completed = false) => ({ schedule, completed } as Task)

describe('upcoming calendar panels', () => {
  it('uses the account date across midnight and DST', () => {
    expect(upcomingDate('Europe/Moscow', now)).toBe('2026-12-01')
    expect(upcomingDate('America/New_York', now)).toBe('2026-11-30')
    expect(upcomingDate('America/New_York', Date.parse('2026-11-01T06:30:00Z'))).toBe('2026-11-01')
  })
  it('includes timed tasks at now and later, excluding overdue and completed ones', () => {
    for (const offset of [-1, 0, 1]) {
      const value = task({ type: 'timed', at: new Date(now + offset).toISOString() })
      expect(taskIsUpcoming(value, '2026-12-01', now)).toBe(offset >= 0)
      expect(taskIsUpcoming({ ...value, completed: true }, '2026-12-01', now)).toBe(false)
    }
  })
  it('keeps all-day tasks today until the account midnight', () => {
    expect(taskIsUpcoming(task({ type: 'allDay', date: '2026-11-30' }), '2026-12-01', now)).toBe(false)
    expect(taskIsUpcoming(task({ type: 'allDay', date: '2026-12-01' }), '2026-12-01', now)).toBe(true)
    expect(taskIsUpcoming(task({ type: 'allDay', date: '2026-12-01' }, true), '2026-12-01', now)).toBe(false)
  })
  it('keeps ongoing events but excludes them at the exclusive end', () => {
    const event = { schedule: { type: 'timed', start: new Date(now - 1000).toISOString(), end: new Date(now + 1).toISOString() } } as PlanlyEvent
    expect(eventIsPast(event, 'Europe/Moscow', now)).toBe(false)
    expect(eventIsPast(event, 'Europe/Moscow', now + 1)).toBe(true)
    expect(eventIsPast({ schedule: { type: 'allDay', startDate: '2026-11-30', endDate: '2026-12-01' } } as PlanlyEvent, 'Europe/Moscow', now)).toBe(true)
  })
})
