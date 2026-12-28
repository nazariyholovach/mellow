import axios from 'axios'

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

export const execute = <TData, TVariables>(document: { toString: () => string }, variables?: TVariables) => {
	return async () => {
		const { data: response } = await axios
			.post<GraphQLResponse<TData>>('/graphql', { query: document.toString(), variables })
			.catch(cause => {
				throw new ApiError('REQUEST_FAILED', cause)
			})

		const error = response.errors?.[0]
		if (error) {
			throw new ApiError(error.extensions?.code, error.message)
		}

		return response.data
	}
}

export const setAccessToken = (token: string) => {
	axios.defaults.headers.common.Authorization = `Bearer ${token}`
}
