import { useLoginMutation } from '@/api'
import { unknownError } from '@/lib/errors'
import { useAppForm } from '@/lib/form'
import { validateEmail } from '@/lib/validation/validateEmail'
import { validateRequired } from '@/lib/validation/validateRequired'
import { authErrors } from '@/modules/auth/constants/errors'
import { FieldError, InkButton } from '@/ui/components/atoms'
import { Flex } from '@/ui/components/primitives'

export function LoginForm() {
	const { mutate: login, error, isPending } = useLoginMutation()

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
				{error && <FieldError role="alert">{authErrors[error.code] ?? unknownError}</FieldError>}
				<form.AppForm>
					<form.Submit isPending={isPending}>
						<InkButton variant="inverse" size="lg">
							Sign in
						</InkButton>
					</form.Submit>
				</form.AppForm>
			</Flex>
		</form>
	)
}
