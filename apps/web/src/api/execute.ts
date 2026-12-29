import axios from 'axios'

import { RefreshDocument } from './generated/api'
import type { RefreshMutation } from './generated/types'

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

export const isApiError = (error: unknown, code?: string): error is ApiError =>
	error instanceof ApiError && (!code || error.code === code)

let refreshing: Promise<void> | undefined

export const execute = <TData, TVariables>(
	document: { toString: () => string },
	variables?: TVariables,
	headers?: RequestInit['headers'],
) => {
	const request = async () => {
		const { data: response } = await axios
			.post<GraphQLResponse<TData>>(
				'/graphql',
				{ query: document.toString(), variables },
				{ headers: Object.fromEntries(new Headers(headers)) },
			)
			.catch(cause => {
				throw new ApiError('REQUEST_FAILED', cause)
			})

		const error = response.errors?.[0]

		if (error) {
			throw new ApiError(error.extensions?.code, error.message)
		}

		return response.data
	}

	return () => {
		const sentAuthorization = axios.defaults.headers.common.Authorization

		return request().catch(async (error: unknown) => {
			if (!isApiError(error, 'UNAUTHENTICATED') || document === RefreshDocument) {
				throw error
			}

			if (axios.defaults.headers.common.Authorization === sentAuthorization) {
				refreshing ??= navigator.locks
					.request('refresh', execute<RefreshMutation, never>(RefreshDocument))
					.then(({ refresh }) => setAccessToken(refresh.accessToken))
					.finally(() => (refreshing = undefined))

				await refreshing
			}

			return request()
		})
	}
}

export const setAccessToken = (token: string) => {
	axios.defaults.headers.common.Authorization = `Bearer ${token}`
}
