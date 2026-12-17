import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router'
import { afterEach, describe, expect, it } from 'vitest'

import { PlanlyLogo } from './PlanlyLogo'

afterEach(cleanup)

describe('PlanlyLogo', () => {
  it('renders the visible brand name and an optional tagline', () => {
    const { container } = render(<PlanlyLogo showTagline />)

    expect(screen.getByText('PLANLY')).toBeInTheDocument()
    expect(screen.getByText('Ваш день в порядке')).toBeInTheDocument()
    expect(container.querySelector('img')).toHaveAttribute('src', '/planly-logo.svg')
    expect(container.querySelector('img')).toHaveAttribute('alt', '')
  })

  it.each(['image', 'text'])('opens the calendar when clicking the logo %s', (part) => {
    render(<MemoryRouter initialEntries={['/settings']}>
      <Routes>
        <Route path="/settings" element={<PlanlyLogo calendarLink />} />
        <Route path="/app" element={<h1>Календарь</h1>} />
      </Routes>
    </MemoryRouter>)

    const link = screen.getByRole('link', { name: 'Planly — календарь' })
    expect(link).toHaveAttribute('href', '/app')
    fireEvent.click(part === 'image' ? link.querySelector('img')! : within(link).getByText('PLANLY'))
    expect(screen.getByRole('heading', { name: 'Календарь' })).toBeInTheDocument()
  })
})
