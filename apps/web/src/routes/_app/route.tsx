import { createFileRoute, Outlet, redirect } from '@tanstack/react-router'

import { isApiError, useMeQuery } from '@/api'

export const Route = createFileRoute('/_app')({
	beforeLoad: async ({ context }) => {
		const { me } = await context.queryClient.query({
			queryKey: useMeQuery.getKey(),
			queryFn: useMeQuery.fetcher(),
			staleTime: ({ state }) => (state.data?.me.emailVerifiedAt ? Infinity : 0),
		})

		if (!me.emailVerifiedAt) {
			throw redirect({ to: '/verify-email' })
		}

		return { me }
	},
	onError: error => {
		if (isApiError(error, 'INVALID_REFRESH_TOKEN') || isApiError(error, 'USER_NOT_FOUND')) {
			throw redirect({ to: '/login' })
		}
	},
	component: Outlet,
})
