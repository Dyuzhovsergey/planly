import { useEffect, useId, useRef, type ReactNode, type RefObject } from 'react'
import { createPortal } from 'react-dom'

interface ModalProps {
  variant?: 'dialog' | 'drawer' | 'sheet' | 'editor'
  headerAction?: ReactNode
  title: string; children: ReactNode; busy?: boolean; focusKey?: string
  role?: 'dialog' | 'alertdialog'; onClose: () => void; fallbackFocusRef: RefObject<HTMLElement | null>
}

const panelClasses = {
  editor: 'flex h-full min-h-0 flex-col bg-[var(--color-surface)] text-[var(--color-ink)]',
  drawer: 'planly-drawer-panel w-[min(20rem,calc(100vw-2rem))] h-dvh overflow-y-auto bg-[var(--color-sidebar)] px-5 pt-[max(1.25rem,env(safe-area-inset-top))] pb-[max(1.25rem,env(safe-area-inset-bottom))] shadow-2xl',
  sheet: 'planly-dialog-panel planly-card max-h-[85dvh] w-full max-w-xl overflow-y-auto rounded-b-none p-5 pb-[max(1.25rem,env(safe-area-inset-bottom))]',
  dialog: 'planly-dialog-panel planly-card my-auto max-h-[calc(100dvh-2rem-var(--planly-cutout-top,0px))] w-full max-w-xl overflow-y-auto p-5 sm:p-6',
}

export function Modal({ variant = 'dialog', title, children, headerAction, busy = false, focusKey, role = 'dialog', onClose, fallbackFocusRef }: ModalProps) {
  const titleID = useId()
  const ref = useRef<HTMLDivElement>(null)
  const editor = variant === 'editor'
  useEffect(() => {
    const target = document.activeElement instanceof HTMLElement ? document.activeElement : null
    const fallback = fallbackFocusRef.current
    const overflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.body.style.overflow = overflow
      if (target?.isConnected) target.focus({ preventScroll: true })
      else fallback?.focus()
    }
  }, [fallbackFocusRef])
  useEffect(() => {
    const target = editor ? ref.current : ref.current?.querySelector<HTMLElement>('[data-autofocus]') ?? ref.current
    target?.focus({ preventScroll: editor })
  }, [editor, focusKey])
  const closeButton = <button className={`planly-button-secondary ${editor ? 'size-12' : 'size-11'} shrink-0 p-0`} type="button" aria-label="Закрыть окно" disabled={busy} onClick={onClose}>×</button>
  const backdropClass = editor
    ? 'fixed inset-0 z-50'
    : `planly-dialog-backdrop fixed inset-0 z-50 grid overflow-y-auto bg-black/50 ${variant === 'drawer' ? 'place-items-start' : variant === 'sheet' ? 'items-end justify-items-center' : 'place-items-center p-4 pt-[max(1rem,var(--planly-cutout-top,0px))] sm:p-6 sm:pt-[max(1.5rem,var(--planly-cutout-top,0px))]'}`
  return createPortal(
    <div className={backdropClass} onMouseDown={(event) => { if (event.target === event.currentTarget && !busy) onClose() }}>
      <div ref={ref} tabIndex={-1} role={role} aria-modal="true" aria-labelledby={titleID} aria-busy={busy}
        className={panelClasses[variant]}
        onKeyDown={(event) => {
          if (event.key === 'Escape') { event.preventDefault(); if (!busy) onClose(); return }
          if (event.key !== 'Tab') return
          const nodes = Array.from(ref.current?.querySelectorAll<HTMLElement>('button, input, select, textarea, a[href], [tabindex]') ?? [])
            .filter((node) => !node.hasAttribute('disabled') && node.tabIndex >= 0 && !node.hasAttribute('hidden'))
          const first = nodes[0]; const last = nodes.at(-1)
          if (!first || !last) { event.preventDefault(); return }
          if (event.shiftKey && (document.activeElement === first || document.activeElement === ref.current)) { event.preventDefault(); last.focus() }
          else if (!event.shiftKey && document.activeElement === last) { event.preventDefault(); first.focus() }
        }}>
        <div className={editor ? 'planly-editor-header flex shrink-0 items-center gap-2 border-b border-[var(--color-border)] bg-[var(--color-sidebar)] px-3 py-2 sm:px-5' : 'mb-5 flex items-start justify-between gap-3'}>
          {editor && closeButton}
          <h2 id={titleID} className={editor ? 'min-w-0 flex-1 wrap-anywhere font-semibold' : 'break-words text-xl font-semibold'}>{title}</h2>
          {editor ? headerAction : closeButton}
        </div>
        {editor ? (
          <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-4 py-4 sm:px-6">
            <div className="mx-auto max-w-xl">{children}</div>
          </div>
        ) : children}
      </div>
    </div>, document.body,
  )
}
