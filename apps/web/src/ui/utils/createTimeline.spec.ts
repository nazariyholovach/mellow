import { describe, expect, it, vi } from 'vitest'

import { createTimeline } from './createTimeline'

describe('createTimeline', () => {
	it('plays clips one after another', () => {
		const first = vi.fn()
		const second = vi.fn()
		const { duration, seek } = createTimeline([
			{ duration: 1, update: first },
			{ duration: 2, update: second },
		])

		seek(2)

		expect(duration).toBe(3)
		expect(first).toHaveBeenLastCalledWith(1)
		expect(second.mock.lastCall?.[0]).toBeCloseTo(0.5)
	})

	it('starts the next clip together with a background clip', () => {
		const next = vi.fn()
		const { duration, seek } = createTimeline([
			{ duration: 1, overlapsNext: true, update: vi.fn() },
			{ duration: 1, update: next },
		])

		seek(0.5)

		expect(duration).toBe(1)
		expect(next.mock.lastCall?.[0]).toBeCloseTo(0.5)
	})

	it('keeps the speed of a linear clip constant', () => {
		const eased = vi.fn()
		const linear = vi.fn()
		const { seek } = createTimeline([
			{ duration: 4, overlapsNext: true, update: eased },
			{ duration: 4, isLinear: true, update: linear },
		])

		seek(1)

		expect(linear).toHaveBeenLastCalledWith(0.25)
		expect(eased.mock.lastCall?.[0]).toBeLessThan(0.25)
	})

	it('does not update clips that have not changed', () => {
		const update = vi.fn()
		const { seek } = createTimeline([
			{ duration: 1, update },
			{ duration: 2, update: vi.fn() },
		])
		seek(1.5)
		update.mockClear()

		seek(2)

		expect(update).not.toHaveBeenCalled()
	})

	it.each([
		['the start', 0, 'first'],
		['the end', 2, 'second'],
	])('updates the current clip last at %s', (_, time, expected) => {
		const updated: string[] = []
		const { seek } = createTimeline([
			{ duration: 1, update: () => updated.push('first') },
			{ duration: 1, update: () => updated.push('second') },
		])

		seek(time)

		expect(updated.at(-1)).toBe(expected)
	})
})
