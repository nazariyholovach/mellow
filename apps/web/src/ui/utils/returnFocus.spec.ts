import { beforeEach, describe, expect, it, vi } from 'vitest'

import { returnFocus } from './returnFocus'

describe('returnFocus', () => {
	beforeEach(() => {
		document.body.innerHTML = '<button>Open</button><input />'
	})

	it.each([
		['keydown', true],
		['pointerdown', false],
	])('after %s shows the focus ring: %s', (eventName, focusVisible) => {
		const button = document.querySelector('button')!
		const focus = vi.spyOn(button, 'focus')

		document.dispatchEvent(new Event(eventName))
		returnFocus(button)

		expect(focus).toHaveBeenCalledWith({ preventScroll: true, focusVisible })
	})

	it('keeps focus on another element', () => {
		const input = document.querySelector('input')!
		input.focus()

		returnFocus(document.querySelector('button'))

		expect(document.activeElement).toBe(input)
	})
})
