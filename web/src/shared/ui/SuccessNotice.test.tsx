import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { useState } from 'react'
import { afterEach, expect, it, vi } from 'vitest'
import { SuccessNotice } from './SuccessNotice'

afterEach(() => {
  cleanup()
  vi.useRealTimers()
})

function Example() {
  const [notice, setNotice] = useState('')
  return <>
    <button onClick={() => setNotice('Сохранено')}>Сохранить</button>
    <button onClick={() => setNotice('Удалено')}>Удалить</button>
    {notice && <SuccessNotice onDismiss={() => setNotice('')}>{notice}</SuccessNotice>}
  </>
}

it('dismisses confirmations automatically and gives the next message its own timer', () => {
  vi.useFakeTimers()
  render(<Example />)
  fireEvent.click(screen.getByRole('button', { name: 'Сохранить' }))
  expect(screen.getByRole('status')).toHaveTextContent('Сохранено')
  act(() => vi.advanceTimersByTime(3000))
  fireEvent.click(screen.getByRole('button', { name: 'Удалить' }))
  act(() => vi.advanceTimersByTime(3999))
  expect(screen.getByRole('status')).toHaveTextContent('Удалено')
  act(() => vi.advanceTimersByTime(1))
  expect(screen.queryByRole('status')).not.toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: 'Удалить' }))
  expect(screen.getByRole('status')).toHaveTextContent('Удалено')
})
