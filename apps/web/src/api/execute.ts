import axios from 'axios'

import { RefreshDocument, type RefreshMutation } from './generated'

type GraphQLResponse<TData> = {
	data: TData
	errors?: {
		message: string
		extensions?: { code?: string }
	}[]
}

export class ApiError extends Error {
	code: string

	constructor(code = 'UNKNOWN', cause?: unknown) {
		super(code, { cause })
		this.code = code
	}
}

let refreshing: Promise<void> | undefined

export const execute = <TData, TVariables>(
	document: { toString: () => string },
	variables?: TVariables,
	canRefresh = true,
) => {
	return async (): Promise<TData> => {
		const { data: response } = await axios
			.post<GraphQLResponse<TData>>('/graphql', { query: document.toString(), variables })
			.catch(cause => {
				throw new ApiError('REQUEST_FAILED', cause)
			})

		const error = response.errors?.[0]

		if (canRefresh && error?.extensions?.code === 'UNAUTHENTICATED') {
			refreshing ??= navigator.locks
				.request('refresh', () => execute<RefreshMutation, undefined>(RefreshDocument, undefined, false)())
				.then(({ refresh }) => setAccessToken(refresh.accessToken))
				.finally(() => (refreshing = undefined))

			await refreshing

			return execute<TData, TVariables>(document, variables, false)()
		}

		if (error) {
			throw new ApiError(error.extensions?.code, error.message)
		}

		return response.data
	}
}

export const setAccessToken = (token: string) => {
	axios.defaults.headers.common.Authorization = `Bearer ${token}`
}
