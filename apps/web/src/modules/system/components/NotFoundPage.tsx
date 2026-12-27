import { Link } from '@tanstack/react-router'

import { Heading, InkButton, Marker, Text } from '@/ui/components/atoms'
import { Flex } from '@/ui/components/primitives'

import styles from './NotFoundPage.module.css'
import { NotFoundScene } from './NotFoundScene'

export function NotFoundPage() {
	return (
		<Flex as="main" className={styles.root} vertical align="center" justify="center" gap="xl">
			<NotFoundScene />
			<Flex vertical align="center" gap="lg">
				<Flex vertical align="center" gap="sm">
					<Heading level={1}>
						There’s a <Marker>hole</Marker> where this page was
					</Heading>
					<Text size="lg" muted>
						It was moved, erased, or never drawn. Someone already moved in.
					</Text>
				</Flex>
				<InkButton variant="inverse" size="lg" asChild>
					<Link to="/">Go home</Link>
				</InkButton>
			</Flex>
		</Flex>
	)
}
