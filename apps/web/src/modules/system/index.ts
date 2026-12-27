import { lazyRouteComponent } from '@tanstack/react-router'

export * from './components/ErrorPage'
export * from './utils/removeLoadingScreen'

export const NotFoundPage = lazyRouteComponent(() => import('./components/NotFoundPage'), 'NotFoundPage')
