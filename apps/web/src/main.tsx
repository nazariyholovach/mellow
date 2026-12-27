import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClientProvider } from '@tanstack/react-query'
import { RouterProvider } from '@tanstack/react-router'

import { queryClient } from './lib/queryClient'
import { router } from './lib/router'
import { removeLoadingScreen, waitForLogo } from './modules/system'

const stopWaiting = router.subscribe('onRendered', () => {
	stopWaiting()
	removeLoadingScreen()
})

// Animations start on mount, so mount only when the loading screen is ready to leave
await Promise.all([router.load(), waitForLogo()])

createRoot(document.getElementById('root')!).render(
	<StrictMode>
		<QueryClientProvider client={queryClient}>
			<RouterProvider router={router} />
		</QueryClientProvider>
	</StrictMode>,
)
