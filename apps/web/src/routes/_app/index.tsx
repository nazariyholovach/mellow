import { createFileRoute } from '@tanstack/react-router'

import { Heading, Logo, Marker, Text } from '@/ui/components/atoms'
import { Flex } from '@/ui/components/primitives'

function HomePage() {
	const { me } = Route.useRouteContext()

	return (
		<Flex as="main" vertical align="center" justify="center" gap="lg">
			<Logo withName />
			<Flex vertical align="center" gap="xs">
				<Heading level={1} size="lg">
					You’re <Marker>in</Marker>
				</Heading>
				<Text muted>Signed in as {me.email}</Text>
			</Flex>
		</Flex>
	)
}

// TODO: replace the placeholder with a real home page
export const Route = createFileRoute('/_app/')({ component: HomePage })
