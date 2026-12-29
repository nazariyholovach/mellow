import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { unknownError } from '@/lib/errors'

import { RequestError } from './RequestError'

vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)

const messages = { EMAIL_TAKEN: 'This email already has an account', INVALID_CREDENTIALS: 'Wrong email or password' }

describe('RequestError', () => {
	let root: Root
	let container: HTMLElement

	beforeEach(() => {
		container = document.createElement('div')
		root = createRoot(container)
	})

	afterEach(() => act(() => root.unmount()))

	it('shows nothing without an error', () => {
		act(() => root.render(<RequestError messages={messages} isPending={false} />))

		expect(container.textContent).toBe('')
	})

	it.each([
		['the message of a known error', 'EMAIL_TAKEN', messages.EMAIL_TAKEN],
		['a general message for an unknown error', 'SOMETHING_ELSE', unknownError],
		['a general message for an inherited object', '__proto__', unknownError],
		['a general message for an inherited function', 'constructor', unknownError],
	])('shows %s', (_, code, message) => {
		act(() => root.render(<RequestError code={code} messages={messages} isPending={false} />))

		expect(container.querySelector('[role="alert"]')?.textContent).toBe(message)
	})

	it('keeps the last error while a new request is running', () => {
		act(() => root.render(<RequestError code="EMAIL_TAKEN" messages={messages} isPending={false} />))
		act(() => root.render(<RequestError messages={messages} isPending />))

		expect(container.textContent).toBe(messages.EMAIL_TAKEN)
	})

	it.each([
		['removes the last error after a successful request', undefined, ''],
		['replaces the last error after another failed request', 'INVALID_CREDENTIALS', messages.INVALID_CREDENTIALS],
	])('%s', (_, code, expected) => {
		act(() => root.render(<RequestError code="EMAIL_TAKEN" messages={messages} isPending={false} />))
		act(() => root.render(<RequestError messages={messages} isPending />))
		act(() => root.render(<RequestError code={code} messages={messages} isPending={false} />))

		expect(container.textContent).toBe(expected)
	})
})
