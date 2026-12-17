import { TaskListItems } from './TaskListItems'
import type { Task } from './types'

interface TaskAgendaProps {
  tasks: Task[]
  timeZone: string
  title: string
  csrfToken: string
  onAuthenticationRequired: () => void
  onEditTask: (task: Task) => void
  onTaskUpdated: (task: Task) => void
  onDeleteTask: (task: Task) => void
}

export function TaskAgenda({
  tasks,
  timeZone,
  title,
  csrfToken,
  onAuthenticationRequired,
  onEditTask,
  onTaskUpdated,
  onDeleteTask,
}: TaskAgendaProps) {
  return (
    <section className="planly-card p-4" aria-labelledby="task-agenda-title">
      <h2 className="text-lg font-semibold" id="task-agenda-title">{title}</h2>

      <div className="mt-2">
        <TaskListItems
          tasks={tasks}
          timeZone={timeZone}
          csrfToken={csrfToken}
          onAuthenticationRequired={onAuthenticationRequired}
          onEditTask={onEditTask}
          onTaskUpdated={onTaskUpdated}
          onDeleteTask={onDeleteTask}
          ariaLabel="Предстоящие задачи"
        />
      </div>
    </section>
  )
}
