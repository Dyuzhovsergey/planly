import { useEffect, useState } from 'react'
import { Temporal } from 'temporal-polyfill'

/** Recalculate time-based lists at their next change, or when the screen becomes active. */
export function useScheduleClock(timeZone: string, boundaries: readonly number[]) {
  const [now, setNow] = useState(Date.now)
  useEffect(() => {
    const tomorrow = Temporal.Instant.fromEpochMilliseconds(now)
      .toZonedDateTimeISO(timeZone).add({ days: 1 }).startOfDay().epochMilliseconds
    const next = boundaries.reduce((earliest, value) =>
      value > now && value < earliest ? value : earliest, tomorrow)
    const update = () => setNow(Date.now())
    const onVisibilityChange = () => { if (!document.hidden) update() }
    const timeout = window.setTimeout(update, Math.max(1, next - Date.now()))
    window.addEventListener('focus', update)
    document.addEventListener('visibilitychange', onVisibilityChange)
    return () => {
      window.clearTimeout(timeout)
      window.removeEventListener('focus', update)
      document.removeEventListener('visibilitychange', onVisibilityChange)
    }
  }, [boundaries, now, timeZone])
  return now
}
