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
		act(() => root.render(<RequestError error={null} messages={messages} isPending={false} />))

		expect(container.textContent).toBe('')
	})

	it.each([
		['the message of a known error', 'EMAIL_TAKEN', messages.EMAIL_TAKEN],
		['a general message for an unknown error', 'SOMETHING_ELSE', unknownError],
	])('shows %s', (_, code, message) => {
		act(() => root.render(<RequestError error={{ code }} messages={messages} isPending={false} />))

		expect(container.querySelector('[role="alert"]')?.textContent).toBe(message)
	})

	it('keeps the last error while a new request is running', () => {
		act(() => root.render(<RequestError error={{ code: 'EMAIL_TAKEN' }} messages={messages} isPending={false} />))
		act(() => root.render(<RequestError error={null} messages={messages} isPending />))

		expect(container.textContent).toBe(messages.EMAIL_TAKEN)
	})

	it.each([
		['removes the last error after a successful request', null, ''],
		[
			'replaces the last error after another failed request',
			{ code: 'INVALID_CREDENTIALS' },
			messages.INVALID_CREDENTIALS,
		],
	])('%s', (_, error, expected) => {
		act(() => root.render(<RequestError error={{ code: 'EMAIL_TAKEN' }} messages={messages} isPending={false} />))
		act(() => root.render(<RequestError error={null} messages={messages} isPending />))
		act(() => root.render(<RequestError error={error} messages={messages} isPending={false} />))

		expect(container.textContent).toBe(expected)
	})
})
