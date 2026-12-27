import { createFileRoute, redirect } from '@tanstack/react-router'

// TODO: replace the redirect with a real home page
export const Route = createFileRoute('/')({
	beforeLoad: () => {
		throw redirect({ to: '/login' })
	},
})
