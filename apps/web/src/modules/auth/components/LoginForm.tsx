import { useQueryClient } from '@tanstack/react-query'

import { setAccessToken, useLoginMutation } from '@/api'
import { RequestError, useAppForm } from '@/lib/form'
import { validateEmail } from '@/lib/validation/validateEmail'
import { validateRequired } from '@/lib/validation/validateRequired'
import { authErrors } from '@/modules/auth/constants/errors'
import { InkButton } from '@/ui/components/atoms'
import { Flex } from '@/ui/components/primitives'

type Props = {
	onSuccess: () => void
}

export function LoginForm({ onSuccess }: Props) {
	const queryClient = useQueryClient()
	const {
		mutate: login,
		error,
		isPending,
	} = useLoginMutation({
		mutationFn: variables => navigator.locks.request('refresh', useLoginMutation.fetcher(variables)),
		onSuccess: ({ login }) => {
			setAccessToken(login.accessToken)
			queryClient.removeQueries()
			onSuccess()
		},
	})

	const form = useAppForm({
		defaultValues: { email: '', password: '' },
		onSubmit: ({ value }) => login({ input: value }),
	})

	return (
		<form
			noValidate
			onSubmit={event => {
				event.preventDefault()
				form.handleSubmit()
			}}
		>
			<Flex vertical>
				<form.AppField name="email" validators={{ onDynamic: ({ value }) => validateEmail(value) }}>
					{field => <field.TextField label="Email" type="email" autoComplete="email" placeholder="you@example.com" />}
				</form.AppField>
				<form.AppField name="password" validators={{ onDynamic: ({ value }) => validateRequired(value) }}>
					{field => (
						<field.PasswordField label="Password" autoComplete="current-password" placeholder="Your password" />
					)}
				</form.AppField>
				<RequestError code={error?.code} isPending={isPending} messages={authErrors} />
				<form.AppForm>
					<form.Submit>
						<InkButton variant="inverse" size="lg" isLoading={isPending}>
							Sign in
						</InkButton>
					</form.Submit>
				</form.AppForm>
			</Flex>
		</form>
	)
}
