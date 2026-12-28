import { createFileRoute, redirect } from '@tanstack/react-router'

import { isApiError, useEmailVerificationQuery } from '@/api'
import { EmailVerification } from '@/modules/auth'

function VerifyEmailPage() {
	const navigate = Route.useNavigate()
	const { emailVerification } = Route.useLoaderData()

	return <EmailVerification {...emailVerification} onSuccess={() => navigate({ to: '/' })} />
}

export const Route = createFileRoute('/verify-email')({
	loader: useEmailVerificationQuery.fetcher(),
	onError: error => {
		if (isApiError(error, 'EMAIL_ALREADY_VERIFIED')) {
			throw redirect({ to: '/' })
		}
		if (isApiError(error, 'INVALID_REFRESH_TOKEN')) {
			throw redirect({ to: '/login' })
		}
	},
	component: VerifyEmailPage,
})
