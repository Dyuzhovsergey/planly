import { isAndroidApp } from '../shared/android'
import { UserAvatar } from '../shared/ui/UserAvatar'
import { CalendarPreferencesContext } from '../shared/calendar/preferences'
import { lazy, Suspense, useEffect, useRef, useState } from 'react'
import { Link, Navigate, NavLink, Outlet, Route, Routes, useLocation, useMatch, useNavigate } from 'react-router'

import { PasswordRecovery } from '../features/session/Recovery'
import { SuccessNotice } from '../shared/ui/SuccessNotice'
import { LoginForm } from '../features/session/LoginForm'
import { RegistrationForm } from '../features/session/RegistrationForm'
import { useSession } from '../features/session/session-context'
import { AndroidPushSession } from '../features/push/AndroidPushSession'
import type { LoginCredentials, RegistrationProof } from '../features/session/types'
import {
  BirthdaysNavIcon, CalendarNavIcon, EventsNavIcon, LogOutIcon, MenuIcon,
  NotesNavIcon, SettingsIcon, TasksNavIcon,
} from '../shared/ui/icons'
import { Modal } from '../shared/ui/Modal'
import { PlanlyLogo } from '../shared/ui/PlanlyLogo'
import { showButtonRipple } from '../shared/ui/button-feedback'

const TaskCalendarDashboard = lazy(() =>
  import('../features/tasks/TaskCalendarDashboard').then((module) => ({
    default: module.TaskCalendarDashboard,
  })),
)

const TaskListPage = lazy(() =>
  import('../features/tasks/TaskListPage').then((module) => ({
    default: module.TaskListPage,
  })),
)

const EventListPage = lazy(() => import('../features/events/EventListPage').then((module) => ({ default: module.EventListPage })))

const BirthdayListPage = lazy(() => import('../features/birthdays/BirthdayListPage').then((module) => ({ default: module.BirthdayListPage })))

const SettingsPage = lazy(() => import('../features/settings/SettingsPage').then((module) => ({ default: module.SettingsPage })))

const NoteListPage = lazy(() => import('../features/notes/NoteListPage').then(module => ({default:module.NoteListPage})))

const AuthorizePage = lazy(() => import('../features/oauth/AuthorizePage').then(module => ({default:module.AuthorizePage})))

type AuthMode = 'login' | 'registration' | 'reset'

export function App() {
  useEffect(() => {
    document.addEventListener('click', showButtonRipple, true)
    return () => document.removeEventListener('click', showButtonRipple, true)
  }, [])
  return (
    <>
      <AndroidPushSession />
      <Routes>
        <Route path="/oauth/authorize" element={<Suspense fallback={<p role="status">Загрузка…</p>}><AuthorizePage /></Suspense>} />
        <Route path="/" element={<SessionEntryRoute />} />
        <Route path="/login" element={<AnonymousRoute mode="login" />} />
        <Route path="/reset-password" element={<AnonymousRoute mode="reset" />} />
        <Route path="/register" element={<AnonymousRoute mode="registration" />} />
        <Route element={<ProtectedAppRoute />}>
          <Route path="/app" element={<CalendarScreen />} />
          <Route path="/tasks" element={<TaskListScreen />} />
          <Route path="/events" element={<EventListScreen />} />
          <Route path="/birthdays" element={<BirthdayListScreen />} />
          <Route path="/notes" element={<NotesScreen />} />
          <Route path="/settings" element={<SettingsScreen />} />
        </Route>
        <Route path="*" element={<SessionEntryRoute />} />
      </Routes>
    </>
  )
}

function SessionEntryRoute() {
  const { state } = useSession()

  if (state.status === 'loading' || state.status === 'error') {
    return <SessionStatus />
  }

  return <Navigate replace to={state.status === 'authenticated' ? '/app' : '/login'} />
}

function AnonymousRoute({ mode }: { mode: AuthMode }) {
  const { state } = useSession()

  if (state.status === 'loading' || state.status === 'error') {
    return <SessionStatus />
  }
  if (state.status === 'authenticated') {
    return <Navigate replace to="/app" />
  }

  return <AuthScreen mode={mode} />
}

function ProtectedAppRoute() {
  const { state } = useSession()

  if (state.status === 'loading' || state.status === 'error') {
    return <SessionStatus />
  }
  if (state.status === 'anonymous') {
    return <Navigate replace to="/login" state={state.deleteAt ? { deleteAt: state.deleteAt } : null} />
  }

  return <AuthenticatedAppShell />
}

function SessionStatus() {
  const { state, retry } = useSession()

  return (
    <main className="planly-auth grid min-h-dvh place-items-center px-4 py-10 sm:px-6">
      <section className="planly-card w-full max-w-xl p-6 sm:p-8">
        <PlanlyLogo compact />
        {state.status === 'loading' && <span className="sr-only" role="status">Восстанавливаем сессию…</span>}
        {state.status === 'error' && (
          <div className="mt-6" role="alert">
            <p className="text-[var(--color-danger)]">Не удалось связаться с Planly API.</p>
            <button className="planly-button-primary mt-4" type="button" onClick={retry}>
              Повторить
            </button>
          </div>
        )}
      </section>
    </main>
  )
}

function AuthScreen({ mode }: { mode: AuthMode }) {
  const { login, register } = useSession()
  const location = useLocation()
  const navigate = useNavigate()

  async function handleLogin(credentials: LoginCredentials) {
    await login(credentials)
    navigate('/app', { replace: true })
  }

  async function handleRegistration(input: RegistrationProof) {
    await register(input)
    navigate('/app', { replace: true })
  }

  const isRegistration = mode === 'registration'

  return (
    <main className="planly-auth grid min-h-dvh place-items-center px-4 py-10 sm:px-6">
      <div className="planly-auth-layout">
        <aside className="planly-auth-story" aria-label="О Planly">
          <p className="planly-eyebrow">В своём ритме</p>
          <p className="planly-auth-title">Место для<br />всех ваших<br /><span className="text-[var(--color-accent)]">планов.</span></p>
          <p className="mt-6 max-w-sm text-base leading-7 text-[var(--color-muted)]">Задачи, встречи и важные даты — вместе. Освободите внимание для того, что любите.</p>
          <div className="planly-auth-preview" aria-hidden="true">
            <div><span>09:00 · ЗАДАЧА</span>Начать день с главного</div>
            <div><span>14:30 · ВСТРЕЧА</span>Обсудить новые идеи</div>
            <div><span>ВЕСЬ ДЕНЬ · ДЕНЬ РОЖДЕНИЯ</span>Не забыть поздравить</div>
          </div>
        </aside>
        <section className="planly-card mx-auto w-full max-w-xl p-6 sm:p-8">
          <PlanlyLogo compact />
          {mode === 'reset' ? <PasswordRecovery /> : (
            <>
              {!isRegistration && <h1 className="mt-6 text-3xl font-semibold text-[var(--color-ink)]">Войдите в Planly</h1>}
              {isRegistration ? (
                <RegistrationForm onRegister={handleRegistration} />
              ) : (
                <>
                  {location.state?.deleteAt && (
                    <SuccessNotice className="mt-4" onDismiss={() => void navigate('/login', { replace: true, state: null })}>
                      {`Вы вышли на всех устройствах. Восстановить аккаунт можно до ${new Date(location.state.deleteAt).toLocaleString('ru-RU')}.`}
                    </SuccessNotice>
                  )}
                  {location.state?.passwordReset && (
                    <SuccessNotice className="mt-4" onDismiss={() => void navigate('/login', { replace: true, state: null })}>
                      Пароль изменён. Войдите с новым паролем.
                    </SuccessNotice>
                  )}
                  <LoginForm onLogin={handleLogin} />
                  <Link to="/reset-password" className="mt-2 inline-flex min-h-12 w-full items-center justify-center rounded-md text-sm font-semibold text-[var(--color-accent-strong)]">Забыли пароль?</Link>
                </>
              )}
              <p className="mt-6 text-center text-sm text-[var(--color-muted)]">
                {isRegistration ? 'Уже зарегистрированы?' : 'Нет аккаунта?'}{' '}
                <Link
                  className="inline-flex min-h-11 items-center rounded-md px-2 font-semibold text-[var(--color-accent-strong)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]"
                  to={isRegistration ? '/login' : '/register'}
                >
                  {isRegistration ? 'Войти' : 'Создать аккаунт'}
                </Link>
              </p>
            </>
          )}
        </section>
      </div>
    </main>
  )
}

function AuthenticatedAppShell() {
  const { state, logout } = useSession()
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const androidApp = isAndroidApp()
  const inSettings = useMatch('/settings')
  const [isLoggingOut, setIsLoggingOut] = useState(false)
  const [logoutError, setLogoutError] = useState(false)
  const [isMenuOpen, setIsMenuOpen] = useState(false)
  const menuButtonRef = useRef<HTMLButtonElement>(null)
  const [header, setHeader] = useState({ pathname, hidden: false })
  if (header.pathname !== pathname) setHeader({ pathname, hidden: false })

  useEffect(() => {
    const mobile = window.matchMedia?.('(width < 1024px)')
    const threshold = 12
    let extreme = Math.max(0, window.scrollY)
    let hidden = false

    function onScroll() {
      if (!androidApp && !mobile?.matches) return
      const position = Math.max(0, window.scrollY)
      // Measure from the latest extreme so small movements don't toggle the header.
      extreme = hidden ? Math.max(extreme, position) : Math.min(extreme, position)
      const nextHidden = position > threshold && (hidden
        ? extreme - position < threshold
        : position - extreme >= threshold)
      if (nextHidden === hidden) return
      hidden = nextHidden
      extreme = position
      setHeader({ pathname, hidden })
    }

    function reset() {
      hidden = false
      extreme = Math.max(0, window.scrollY)
      setHeader({ pathname, hidden: false })
    }

    window.addEventListener('scroll', onScroll, { passive: true })
    mobile?.addEventListener('change', reset)
    return () => {
      window.removeEventListener('scroll', onScroll)
      mobile?.removeEventListener('change', reset)
    }
  }, [androidApp, pathname])

  useEffect(() => {
    if (androidApp) window.scrollTo(0, 0)
  }, [androidApp, pathname])

  useEffect(() => {
    if (androidApp || !isMenuOpen || typeof window.matchMedia !== 'function') return
    const media = window.matchMedia('(min-width: 1024px)')
    const closeOnDesktop = () => { if (media.matches) setIsMenuOpen(false) }
    closeOnDesktop()
    media.addEventListener('change', closeOnDesktop)
    return () => media.removeEventListener('change', closeOnDesktop)
  }, [androidApp, isMenuOpen])

  if (state.status !== 'authenticated') {
    return null
  }

  async function handleLogout() {
    if (isLoggingOut) return
    setIsLoggingOut(true)
    setLogoutError(false)
    try {
      await logout()
      navigate('/login', { replace: true })
    } catch {
      setLogoutError(true)
    } finally {
      setIsLoggingOut(false)
    }
  }

  return (
    <main className={`min-h-dvh bg-[var(--color-canvas)] text-[var(--color-ink)] ${androidApp ? 'planly-android-app' : ''}`}>
      <a className="planly-skip-link" href="#planly-workspace">Перейти к основному содержимому</a>
      <div className={`mx-auto grid min-h-dvh max-w-[1720px] ${androidApp ? '' : 'lg:grid-cols-[14rem_minmax(0,1fr)]'}`}>
        {!androidApp && <aside className="hidden border-r border-[var(--color-border)] bg-[var(--color-sidebar)] px-5 py-6 lg:sticky lg:top-0 lg:flex lg:h-dvh lg:self-start lg:flex-col" aria-label="Основная навигация">
          <div className="shrink-0"><PlanlyLogo showTagline calendarLink /></div>
          <nav className="mt-10 min-h-0 flex-1 space-y-1 overflow-y-auto pb-4" aria-label="Разделы приложения">
            <AppNavigationLinks />
          </nav>
          <div className="mt-auto shrink-0 rounded-2xl border border-[var(--color-border)] bg-[var(--color-surface)] p-4">
            <p className="text-xs font-medium uppercase tracking-[0.12em] text-[var(--color-muted)]">Аккаунт</p>
            <Link to="/settings" aria-label="Настройки профиля" className="mt-2 flex min-h-11 min-w-0 items-center gap-2 rounded-lg font-semibold focus-visible:outline-2 focus-visible:outline-[var(--color-focus)]"><UserAvatar name={state.user.displayName || state.user.username} src={state.user.avatarUrl} /><span className="truncate" title={state.user.displayName || state.user.username}>{state.user.displayName || state.user.username}</span></Link>
            <button className="mt-3 flex min-h-11 w-full cursor-pointer items-center gap-2 rounded-xl px-2 text-sm font-semibold text-[var(--color-muted)] transition-colors hover:bg-[var(--color-surface-muted)] hover:text-[var(--color-ink)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] disabled:cursor-not-allowed disabled:opacity-60" type="button" disabled={isLoggingOut} onClick={handleLogout}>
              <LogOutIcon className="size-4" />{isLoggingOut ? 'Выходим…' : 'Выйти'}
            </button>
          </div>
        </aside>}

        <div className="min-w-0">
          <header className={`planly-mobile-header sticky top-0 z-30 flex items-center justify-between border-b border-[var(--color-border)] bg-[var(--color-sidebar)] px-4 py-3 pt-[max(0.75rem,env(safe-area-inset-top))] ${androidApp ? '' : 'lg:hidden'}`} data-hidden={header.hidden && !isMenuOpen}>
            <div className="planly-header-brand flex min-w-0 items-center gap-2">
              {!androidApp && <button ref={menuButtonRef} type="button" className="planly-button-secondary size-11 shrink-0 p-0" aria-label="Открыть меню" aria-haspopup="dialog" aria-expanded={isMenuOpen} onClick={() => setIsMenuOpen(true)}><MenuIcon /></button>}
              <PlanlyLogo compact calendarLink />
            </div>
            <div className="flex items-center gap-1"><Link to="/settings" aria-label="Настройки профиля" className="grid size-11 place-items-center rounded-xl text-[var(--color-muted)] hover:text-[var(--color-ink)] focus-visible:outline-2 focus-visible:outline-[var(--color-focus)]"><UserAvatar name={state.user.displayName || state.user.username} src={state.user.avatarUrl} className="size-8 text-sm" /></Link>
            {!androidApp && <button className="grid size-11 cursor-pointer place-items-center rounded-xl text-[var(--color-muted)] hover:bg-[var(--color-surface-muted)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]" type="button" aria-label="Выйти из мобильного интерфейса" disabled={isLoggingOut} onClick={handleLogout}><LogOutIcon /></button>}</div>
          </header>
          <div className="p-3 sm:p-5 lg:p-7" id="planly-workspace">
            {logoutError && !androidApp && <p className="planly-error mb-4" role="alert">Не удалось выйти. Проверьте соединение и повторите попытку.</p>}
            <CalendarPreferencesContext.Provider value={{ timeFormat: state.user.timeFormat ?? '24h', weekStartsOn: state.user.weekStartsOn ?? 'monday' }}><Outlet /></CalendarPreferencesContext.Provider>
            {androidApp && inSettings && (
              <div className="mx-auto mt-6 max-w-3xl">
                {logoutError && <p className="planly-error mb-3" role="alert">Не удалось выйти. Проверьте соединение и повторите попытку.</p>}
                <button type="button" className="planly-button-secondary w-full" disabled={isLoggingOut} onClick={handleLogout}>
                  <LogOutIcon />{isLoggingOut ? 'Выходим…' : 'Выйти'}
                </button>
              </div>
            )}
          </div>
        </div>
      </div>
      {androidApp && <nav className="planly-android-navigation" aria-label="Основная навигация">
        <div className="planly-android-tabs">
          <AppNavigationLinks compact />
        </div>
      </nav>}
      {!androidApp && isMenuOpen && <Modal title="Меню Planly" variant="drawer" busy={isLoggingOut} fallbackFocusRef={menuButtonRef} onClose={() => setIsMenuOpen(false)}>
        <nav className="space-y-2" onClick={(event) => { if ((event.target as HTMLElement).closest('a')) setIsMenuOpen(false) }} aria-label="Разделы приложения">
          <AppNavigationLinks />
        </nav>
      </Modal>}
    </main>
  )
}

const sections = {
  '/app': { label: 'Календарь', Icon: CalendarNavIcon },
  '/tasks': { label: 'Задачи', Icon: TasksNavIcon },
  '/notes': { label: 'Заметки', Icon: NotesNavIcon },
  '/events': { label: 'Мероприятия', Icon: EventsNavIcon },
  '/birthdays': { label: 'Дни рождения', Icon: BirthdaysNavIcon },
  '/settings': { label: 'Настройки', Icon: SettingsIcon },
} as const

const androidSections = ['/app', '/tasks', '/notes', '/events', '/birthdays'] as const
const webSections = ['/app', '/tasks', '/events', '/birthdays', '/notes', '/settings'] as const

function AppNavigationLinks({ compact = false }: { compact?: boolean }) {
  const routes = compact ? androidSections : webSections
  return routes.map((to) => {
    const { label, Icon } = sections[to]
    if (compact) {
      return (
        <NavLink key={to} to={to} aria-label={label} className="planly-android-tab">
          <span className="planly-tab-icon"><Icon className="size-[1.625rem]" /></span>
        </NavLink>
      )
    }
    return (
      <NavLink key={to} to={to}
        className={({ isActive }) => `planly-navigation-link flex min-h-11 items-center gap-2 rounded-xl px-3 text-sm font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)] ${isActive
          ? 'bg-[var(--color-accent-soft)] text-[var(--color-accent-strong)]'
          : 'text-[var(--color-muted)] hover:bg-[var(--color-surface-muted)] hover:text-[var(--color-ink)]'}`}
      >
        <Icon className="size-5 shrink-0" />
        <span className="min-w-0 break-words text-left">{label}</span>
      </NavLink>
    )
  })
}

function CalendarScreen() {
  const { state, retry } = useSession()
  if (state.status !== 'authenticated') {
    return null
  }

  return (
    <Suspense fallback={null}>
      <TaskCalendarDashboard timeZone={state.user.timeZone} csrfToken={state.csrfToken} onAuthenticationRequired={retry} />
    </Suspense>
  )
}

function TaskListScreen() {
  const { state, retry } = useSession()
  if (state.status !== 'authenticated') {
    return null
  }

  return (
    <Suspense fallback={null}>
      <TaskListPage timeZone={state.user.timeZone} csrfToken={state.csrfToken} onAuthenticationRequired={retry} />
    </Suspense>
  )
}

function EventListScreen() {
  const { state, retry } = useSession()
  if (state.status !== 'authenticated') return null
  return <Suspense fallback={null}>
    <EventListPage timeZone={state.user.timeZone} csrfToken={state.csrfToken} onAuthenticationRequired={retry} />
  </Suspense>
}

function BirthdayListScreen() {
  const { state, retry } = useSession()
  if (state.status !== 'authenticated') return null
  return <Suspense fallback={null}>
    <BirthdayListPage timeZone={state.user.timeZone} csrfToken={state.csrfToken} onAuthenticationRequired={retry} />
  </Suspense>
}

function SettingsScreen() {
  const navigate = useNavigate()
  const { state, retry, saveSettings, saveAvatar } = useSession()
  if (state.status !== 'authenticated') return null
  return <Suspense fallback={null}>
    <SettingsPage csrfToken={state.csrfToken} key={state.user.id} user={state.user} onSave={saveSettings} onSaveAvatar={saveAvatar} onAuthenticationRequired={retry} onClose={() => void navigate('/app')} />
  </Suspense>
}

function NotesScreen(){
 const {state,retry}=useSession()
 if(state.status!=='authenticated')return null
 return <Suspense fallback={null}><NoteListPage key={state.user.id} csrfToken={state.csrfToken} onAuthenticationRequired={retry}/></Suspense>
}
