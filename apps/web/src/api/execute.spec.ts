import axios from 'axios'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { ApiError, execute, setAccessToken } from './execute'

describe('execute', () => {
	const post = vi.spyOn(axios, 'post')

	beforeEach(() => {
		post.mockReset()
	})

	it('sends the document with its variables and returns the data', async () => {
		post.mockResolvedValue({ data: { data: { user: { id: '1' } } } })

		const data = await execute('query User', { id: '1' })()

		expect(post).toHaveBeenCalledWith('/graphql', { query: 'query User', variables: { id: '1' } })
		expect(data).toEqual({ user: { id: '1' } })
	})

	it('reports a failed request', async () => {
		const cause = new Error('Network Error')
		post.mockRejectedValue(cause)

		const error = await execute('query User')().catch((error: unknown) => error)

		expect(error).toBeInstanceOf(ApiError)
		expect(error).toMatchObject({ code: 'REQUEST_FAILED', cause })
	})

	it.each([
		['the code of a GraphQL error', { code: 'EMAIL_TAKEN' }, 'EMAIL_TAKEN'],
		['an unknown code when a GraphQL error has none', undefined, 'UNKNOWN'],
	])('reports %s', async (_, extensions, code) => {
		post.mockResolvedValue({ data: { data: null, errors: [{ message: 'email is already taken', extensions }] } })

		const error = await execute('mutation Register')().catch((error: unknown) => error)

		expect(error).toBeInstanceOf(ApiError)
		expect(error).toMatchObject({ code, cause: 'email is already taken' })
	})
})

describe('setAccessToken', () => {
	it('authorizes requests with the latest token', () => {
		setAccessToken('first')
		setAccessToken('second')

		expect(axios.defaults.headers.common.Authorization).toBe('Bearer second')
	})
})
