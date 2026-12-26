import { createRouter } from '@tanstack/react-router'

import { queryClient } from './queryClient'
import { routeTree } from './routeTree.gen'

export const router = createRouter({
	routeTree,
	context: { queryClient },
	defaultPreload: 'intent',
	defaultPreloadStaleTime: 0,
	scrollRestoration: true,
	// defaultNotFoundComponent: <h1>not found</h1>,
	// defaultErrorComponent: <h1>error</h1>,
	defaultViewTransition: true,
})

declare module '@tanstack/react-router' {
	// eslint-disable-next-line @typescript-eslint/consistent-type-definitions
	interface Register {
		router: typeof router
	}
}
