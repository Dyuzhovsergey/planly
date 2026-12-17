const feedbackControl = 'button, summary, [role="option"], a.planly-button-primary, a.planly-button-secondary, a.planly-button-danger, a.planly-android-tab, a.planly-navigation-link'
const inactiveControl = ':disabled, [aria-disabled="true"], [draggable="true"]'

export function showButtonRipple(event: MouseEvent) {
  if (!(event.target instanceof Element) || window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return
  const button = event.target.closest<HTMLElement>(feedbackControl)
  if (!button || button.matches(inactiveControl) || typeof button.animate !== 'function') return

  const bounds = button.getBoundingClientRect()
  if (!bounds.width || !bounds.height) return
  const width = button.clientWidth
  const height = button.clientHeight
  const x = event.detail === 0 ? width / 2 : Math.max(0, Math.min(width, (event.clientX - bounds.left) * width / bounds.width))
  const y = event.detail === 0 ? height / 2 : Math.max(0, Math.min(height, (event.clientY - bounds.top) * height / bounds.height))
  const reach = Math.hypot(Math.max(x, width - x), Math.max(y, height - y))

  button.querySelector(':scope > .planly-button-ripple')?.remove()
  const clip = document.createElement('span')
  clip.className = 'planly-button-ripple'
  clip.setAttribute('aria-hidden', 'true')
  const wave = document.createElement('span')
  wave.style.left = `${x - reach}px`
  wave.style.top = `${y - reach}px`
  wave.style.width = wave.style.height = `${reach * 2}px`
  clip.append(wave)
  button.append(clip)
  const animation = wave.animate(
    [{ transform: 'scale(0)', opacity: 0.22 }, { transform: 'scale(1)', opacity: 0 }],
    { duration: 420, easing: 'cubic-bezier(0.25, 1, 0.5, 1)' },
  )
  const remove = () => clip.remove()
  void animation.finished.then(remove, remove)
}
