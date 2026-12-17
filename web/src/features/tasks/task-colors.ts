export const taskColors = [
  { value: 'orange', label: 'Оранжевый' },
  { value: 'amber', label: 'Янтарный' },
  { value: 'coral', label: 'Коралловый' },
  { value: 'pink', label: 'Розовый' },
  { value: 'lavender', label: 'Лавандовый' },
  { value: 'blue', label: 'Синий' },
  { value: 'teal', label: 'Бирюзовый' },
  { value: 'green', label: 'Зелёный' },
] as const

export type TaskColor = typeof taskColors[number]['value']

export function taskColorOption(value?: string) {
  return taskColors.find(color => color.value === value) ?? taskColors[0]
}

export function taskColorClass(value?: string) {
  return `planly-task-color-${taskColorOption(value).value}`
}
