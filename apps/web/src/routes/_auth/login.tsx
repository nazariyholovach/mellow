import { createFileRoute } from '@tanstack/react-router'

import { LoginForm } from '@/modules/auth'
import { Anchor, Heading, Marker, Text } from '@/ui/components/atoms'
import { Flex } from '@/ui/components/primitives'

function LoginPage() {
	const navigate = Route.useNavigate()

	return (
		<>
			<Flex vertical gap="xs">
				<Heading level={1} size="lg">
					Welcome <Marker>back</Marker>
				</Heading>
				<Text muted>Your boards are right where you left them.</Text>
			</Flex>
			<LoginForm onSuccess={() => navigate({ to: '/' })} />
			<Text muted>
				New here? <Anchor to="/register">Create an account</Anchor>
			</Text>
		</>
	)
}

export const Route = createFileRoute('/_auth/login')({ component: LoginPage })
