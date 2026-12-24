import axios from 'axios'

type GraphQLResponse<TData> = {
	data: TData
	errors?: {
		message: string
		extensions?: { code?: string }
	}[]
}

export class ApiError extends Error {
	code?: string

	constructor(message: string, code?: string) {
		super(message)
		this.code = code
	}
}

export const execute = <TData, TVariables>(document: { toString: () => string }, variables?: TVariables) => {
	return async (): Promise<TData> => {
		const { data: response } = await axios
			.post<GraphQLResponse<TData>>('/graphql', { query: document.toString(), variables })
			.catch(() => {
				throw new ApiError('Could not reach the server', 'REQUEST_FAILED')
			})

		const error = response.errors?.[0]
		if (error) {
			throw new ApiError(error.message, error.extensions?.code)
		}

		return response.data
	}
}
