import { createFileRoute } from '@tanstack/react-router'

import { OAuthButtons, RegisterForm } from '@/modules/auth'
import { Anchor, Divider, Heading, Marker, Text } from '@/ui/components/atoms'
import { Flex } from '@/ui/components/primitives'

function RegisterPage() {
	const navigate = Route.useNavigate()

	return (
		<>
			<Flex vertical gap="xs">
				<Heading level={1} size="lg">
					Start <Marker>drawing</Marker>
				</Heading>
				<Text muted>Explain anything with a sketch.</Text>
			</Flex>
			<RegisterForm onSuccess={() => navigate({ to: '/verify-email' })} />
			<Divider label="or" />
			<OAuthButtons />
			<Text muted>
				Have an account? <Anchor to="/login">Sign in</Anchor>
			</Text>
		</>
	)
}

export const Route = createFileRoute('/_auth/register')({ component: RegisterPage })
