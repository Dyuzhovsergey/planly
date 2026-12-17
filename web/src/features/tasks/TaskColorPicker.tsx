import { useId, type Ref } from 'react'
import { CheckIcon } from '../../shared/ui/icons'
import { taskColorClass, taskColorOption, taskColors, type TaskColor } from './task-colors'

interface Props {
  value: TaskColor
  onChange: (value: TaskColor) => void
  disabled?: boolean
  error?: string
  inputRef?: Ref<HTMLFieldSetElement>
}

export function TaskColorPicker({ value, onChange, disabled, error, inputRef }: Props) {
  const id = useId()
  return <fieldset ref={inputRef} tabIndex={-1} disabled={disabled}
    aria-invalid={Boolean(error)} aria-describedby={error ? `${id}-error` : undefined}
    className="min-w-0 rounded-lg focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] disabled:opacity-60">
    <legend className="text-sm font-medium">Цвет задачи</legend>
    <div className="mt-2 grid w-fit grid-cols-4 gap-1 sm:grid-cols-8">
      {taskColors.map(({ value: color, label }) => <label key={color} title={label}
        className="relative grid size-11 cursor-pointer place-items-center rounded-lg">
        <input type="radio" name={id} value={color} checked={value === color} aria-label={label}
          className="peer sr-only" onChange={() => onChange(color)} />
        <span className={`planly-task-color-swatch ${taskColorClass(color)} peer-focus-visible:outline-2 peer-focus-visible:outline-offset-4 peer-focus-visible:outline-[var(--color-focus)]`}>
          {value === color && <CheckIcon className="size-4" />}
        </span>
      </label>)}
    </div>
    <p className="mt-1 text-xs text-[var(--color-muted)]">{taskColorOption(value).label}</p>
    {error && <p className="mt-1 text-sm text-[var(--color-danger)]" id={`${id}-error`} role="alert">{error}</p>}
  </fieldset>
}
