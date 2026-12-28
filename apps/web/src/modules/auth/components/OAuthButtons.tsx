import { useCreateOAuthUrlMutation } from '@/api'
import { RequestError } from '@/lib/form'
import { authErrors } from '@/modules/auth/constants/errors'
import { oauthProviders } from '@/modules/auth/constants/oauthProviders'
import { InkButton } from '@/ui/components/atoms'
import { Flex } from '@/ui/components/primitives'

export function OAuthButtons() {
	const {
		mutate: createOAuthUrl,
		variables,
		error,
		isPending,
	} = useCreateOAuthUrlMutation({
		onSuccess: ({ createOAuthUrl }) => window.location.assign(createOAuthUrl.url),
	})

	return (
		<Flex vertical>
			{oauthProviders.map(({ provider, name, Icon }) => {
				const isLoading = isPending && variables.input.provider === provider

				return (
					<InkButton
						key={provider}
						tone="ink"
						size="lg"
						disabled={isPending}
						isLoading={isLoading}
						onClick={() => createOAuthUrl({ input: { provider } })}
					>
						{!isLoading && <Icon />}
						Continue with {name}
					</InkButton>
				)
			})}
			<RequestError error={error} isPending={isPending} messages={authErrors} />
		</Flex>
	)
}
