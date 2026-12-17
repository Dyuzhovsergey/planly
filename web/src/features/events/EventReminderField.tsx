import { useId, useState } from 'react'
import { SelectField } from '../../shared/ui/SelectField'

export const maxReminderMinutes = 365 * 24 * 60

const presets = [
  { value: '0', label: 'Без уведомления' },
  { value: '10', label: 'За 10 минут' },
  { value: '30', label: 'За 30 минут' },
  { value: '60', label: 'За 1 час' },
  { value: '1440', label: 'За 1 день' },
  { value: 'custom', label: 'Другое…' },
]

const units = [
  { value: '1', label: 'Минуты' },
  { value: '60', label: 'Часы' },
  { value: '1440', label: 'Дни' },
]

export function EventReminderField({ initialMinutes, onChange, disabled, error }: {
  initialMinutes: number
  onChange: (minutes: number) => void
  disabled?: boolean
  error?: string
}) {
  const id = useId()
  const [choice, setChoice] = useState(() => presets.some(preset => preset.value === String(initialMinutes)) ? String(initialMinutes) : 'custom')
  const [unit, setUnit] = useState('1')
  const [amount, setAmount] = useState(() => String(initialMinutes || 15))

  function changeCustom(nextAmount: string, nextUnit: string) {
    const total = Number(nextAmount) * Number(nextUnit)
    onChange(/^\d+$/.test(nextAmount) && Number.isSafeInteger(total) && total > 0 && total <= maxReminderMinutes ? total : -1)
  }

  return <div className="space-y-2">
    <label className="block text-sm font-medium" htmlFor={id}>Уведомление</label>
    <SelectField id={id} name="reminderMinutes" label="Уведомление" value={choice}
      options={presets} disabled={disabled} invalid={Boolean(error)}
      describedBy={error ? id + '-error' : undefined}
      onValueChange={(selected) => {
        setChoice(selected)
        if (selected === 'custom') changeCustom(amount, unit)
        else onChange(Number(selected))
      }} />
    {choice === 'custom' && <div className="grid min-w-0 grid-cols-2 gap-3">
      <div className="min-w-0">
        <label className="mb-1 block text-xs text-[var(--color-muted)]" htmlFor={id + '-amount'}>За сколько</label>
        <input id={id + '-amount'} className="planly-input w-full" type="number" inputMode="numeric"
          min={1} max={Math.floor(maxReminderMinutes / Number(unit))} step={1} value={amount} disabled={disabled}
          onChange={event => {
            setAmount(event.target.value)
            changeCustom(event.target.value, unit)
          }} />
      </div>
      <div className="min-w-0">
        <label className="mb-1 block text-xs text-[var(--color-muted)]" htmlFor={id + '-unit'}>Единица времени</label>
        <SelectField id={id + '-unit'} label="Единица времени" value={unit} options={units} disabled={disabled}
          onValueChange={(value) => { setUnit(value); changeCustom(amount, value) }} />
      </div>
    </div>}
    {error && <p id={id + '-error'} className="text-sm text-[var(--color-danger)]" role="alert">{error}</p>}
  </div>
}
