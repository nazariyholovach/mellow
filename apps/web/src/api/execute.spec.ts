import axios from 'axios'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { ApiError, execute, setAccessToken } from './execute'
import { RefreshDocument } from './generated/api'

describe('execute', () => {
	const post = vi.spyOn(axios, 'post')

	beforeEach(() => {
		post.mockReset()
	})

	it('sends the document with its variables and returns the data', async () => {
		post.mockResolvedValue({ data: { data: { user: { id: '1' } } } })

		const data = await execute('query User', { id: '1' })()

		expect(post).toHaveBeenCalledWith('/graphql', { query: 'query User', variables: { id: '1' } }, { headers: {} })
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

	it('refreshes the access token once for parallel requests and retries them', async () => {
		setAccessToken('expired')
		post.mockImplementation(async (_, body) => {
			if ((body as { query: string }).query === RefreshDocument.toString()) {
				return { data: { data: { refresh: { accessToken: 'fresh' } } } }
			}
			if (axios.defaults.headers.common.Authorization === 'Bearer fresh') {
				return { data: { data: { me: { id: '1' } } } }
			}
			return { data: { data: null, errors: [{ message: 'expired', extensions: { code: 'UNAUTHENTICATED' } }] } }
		})

		const results = await Promise.all([execute('query Me')(), execute('query Me')()])

		expect(results).toEqual([{ me: { id: '1' } }, { me: { id: '1' } }])
		expect(post).toHaveBeenCalledTimes(5)
	})

	it('retries without another refresh when the token was refreshed meanwhile', async () => {
		const unauthenticated = {
			data: { data: null, errors: [{ message: 'expired', extensions: { code: 'UNAUTHENTICATED' } }] },
		}
		setAccessToken('expired')

		post.mockResolvedValueOnce(unauthenticated)
		const first = execute('query Me')()

		post.mockReturnValueOnce(first.then(() => unauthenticated))
		const second = execute('query Me')()

		post
			.mockResolvedValueOnce({ data: { data: { refresh: { accessToken: 'fresh' } } } })
			.mockResolvedValue({ data: { data: { me: { id: '1' } } } })

		expect(await Promise.all([first, second])).toEqual([{ me: { id: '1' } }, { me: { id: '1' } }])
		expect(post).toHaveBeenCalledTimes(5)
	})

	it('reports a failed refresh without retrying the request', async () => {
		post
			.mockResolvedValueOnce({
				data: { data: null, errors: [{ message: 'expired', extensions: { code: 'UNAUTHENTICATED' } }] },
			})
			.mockResolvedValueOnce({
				data: { data: null, errors: [{ message: 'invalid', extensions: { code: 'INVALID_REFRESH_TOKEN' } }] },
			})

		const error = await execute('query Me')().catch((error: unknown) => error)

		expect(error).toMatchObject({ code: 'INVALID_REFRESH_TOKEN' })
		expect(post).toHaveBeenCalledTimes(2)
	})

	it('reports an unauthenticated refresh without refreshing again', async () => {
		post.mockResolvedValue({
			data: { data: null, errors: [{ message: 'expired', extensions: { code: 'UNAUTHENTICATED' } }] },
		})

		const error = await execute('query Me')().catch((error: unknown) => error)

		expect(error).toMatchObject({ code: 'UNAUTHENTICATED' })
		expect(post).toHaveBeenCalledTimes(2)
	})

	it('retries only once when the request stays unauthenticated', async () => {
		post
			.mockResolvedValue({
				data: { data: null, errors: [{ message: 'expired', extensions: { code: 'UNAUTHENTICATED' } }] },
			})
			.mockResolvedValueOnce({
				data: { data: null, errors: [{ message: 'expired', extensions: { code: 'UNAUTHENTICATED' } }] },
			})
			.mockResolvedValueOnce({ data: { data: { refresh: { accessToken: 'fresh' } } } })

		const error = await execute('query Me')().catch((error: unknown) => error)

		expect(error).toMatchObject({ code: 'UNAUTHENTICATED' })
		expect(post).toHaveBeenCalledTimes(3)
	})
})

describe('setAccessToken', () => {
	it('authorizes requests with the latest token', () => {
		setAccessToken('first')
		setAccessToken('second')

		expect(axios.defaults.headers.common.Authorization).toBe('Bearer second')
	})
})
