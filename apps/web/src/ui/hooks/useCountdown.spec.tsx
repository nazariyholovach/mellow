import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { useCountdown } from './useCountdown'

vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)

function Countdown({ until }: { until: string }) {
	return useCountdown(until)
}

describe('useCountdown', () => {
	let root: Root
	let container: HTMLElement

	beforeEach(() => {
		vi.useFakeTimers({ now: Date.parse('2026-01-01T00:00:00Z') })
		container = document.createElement('div')
		root = createRoot(container)
	})

	afterEach(() => {
		act(() => root.unmount())
		vi.useRealTimers()
	})

	it('counts the seconds down and stops at zero', () => {
		act(() => root.render(<Countdown until="2026-01-01T00:00:02Z" />))
		expect(container.textContent).toBe('2')

		act(() => vi.advanceTimersByTime(1000))
		expect(container.textContent).toBe('1')

		act(() => vi.advanceTimersByTime(5000))
		expect(container.textContent).toBe('0')
	})

	it('starts again when it gets a later time', () => {
		act(() => root.render(<Countdown until="2026-01-01T00:00:00Z" />))
		act(() => vi.advanceTimersByTime(60_000))
		act(() => root.render(<Countdown until="2026-01-01T00:03:00Z" />))

		expect(container.textContent).toBe('120')
	})
})
