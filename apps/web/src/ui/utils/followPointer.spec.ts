import { beforeEach, describe, expect, it, vi } from 'vitest'

import { followPointer } from './followPointer'

vi.mock('motion', () => ({
	frame: { read: (callback: VoidFunction) => callback(), render: (callback: VoidFunction) => callback() },
	cancelFrame: vi.fn(),
}))

describe('followPointer', () => {
	let node: HTMLElement
	let stopFollowing: VoidFunction

	beforeEach(() => {
		node = document.createElement('div')
		vi.spyOn(node, 'getBoundingClientRect').mockReturnValue(new DOMRect(80, 80, 40, 40))
		stopFollowing = followPointer(node) as VoidFunction

		return () => stopFollowing()
	})

	it.each([
		['the middle', 100, 100, '0', '0'],
		['a near point', 180, 100, '0.5', '0'],
		['a far point', 100, -900, '0', '-1'],
	])('looks at %s', (_, clientX, clientY, x, y) => {
		window.dispatchEvent(new PointerEvent('pointermove', { clientX, clientY }))

		expect(node.style.getPropertyValue('--look-x')).toBe(x)
		expect(node.style.getPropertyValue('--look-y')).toBe(y)
	})

	it('stops following', () => {
		stopFollowing()

		window.dispatchEvent(new PointerEvent('pointermove', { clientX: 500, clientY: 500 }))

		expect(node.style.getPropertyValue('--look-x')).toBe('')
	})
})
