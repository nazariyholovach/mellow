import { QueryClient } from '@tanstack/react-query'

export const queryClient = new QueryClient({
	defaultOptions: {
		queries: {
			retry: false, // 99.99% of the time, it's not worth it
			refetchOnWindowFocus: false,
		},
		mutations: {
			retry: false, // Not all endpoints are idempotent, so we don't want to retry them
		},
	},
})
