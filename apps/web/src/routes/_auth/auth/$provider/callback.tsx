import { createFileRoute, notFound, redirect } from '@tanstack/react-router'

import { isApiError, setAccessToken, useLoginWithOAuthMutation } from '@/api'
import { oauthProviders } from '@/modules/auth'

type Search = {
	code?: string
	state?: string
	error?: string
}

export const Route = createFileRoute('/_auth/auth/$provider/callback')({
	validateSearch: ({ code, state, error }): Search => ({
		code: code ? String(code) : undefined,
		state: state ? String(state) : undefined,
		error: error ? String(error) : undefined,
	}),
	loaderDeps: ({ search }) => search,
	loader: async ({ params, deps: { code = '', state = '', error } }) => {
		const oauthProvider = oauthProviders.find(({ provider }) => provider.toLowerCase() === params.provider)
		if (!oauthProvider) {
			throw notFound()
		}

		if (error) {
			throw redirect({ to: '/login', search: { error } })
		}

		const { loginWithOAuth } = await navigator.locks.request(
			'refresh',
			useLoginWithOAuthMutation.fetcher({ input: { provider: oauthProvider.provider, code, state } }),
		)

		setAccessToken(loginWithOAuth.accessToken)
		throw redirect({ to: '/' })
	},
	onError: error => {
		if (isApiError(error)) {
			throw redirect({ to: '/login', search: { error: error.code } })
		}
	},
})
