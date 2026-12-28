import { lazyRouteComponent } from '@tanstack/react-router'

export * from './components/ErrorPage'
export * from './components/InkFlood'
export * from './utils/removeLoadingScreen'

export const NotFoundPage = lazyRouteComponent(() => import('./components/NotFoundPage'), 'NotFoundPage')
