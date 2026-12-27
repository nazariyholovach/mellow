import type { QueryClient } from '@tanstack/react-query'
import { createRootRouteWithContext, Outlet } from '@tanstack/react-router'

import { ErrorPage, NotFoundPage } from '@/modules/system'

type RouterContext = {
	queryClient: QueryClient
}

export const Route = createRootRouteWithContext<RouterContext>()({
	component: Outlet,
	errorComponent: ErrorPage,
	notFoundComponent: NotFoundPage,
})
