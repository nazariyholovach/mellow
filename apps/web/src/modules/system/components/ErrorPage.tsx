import { useQueryErrorResetBoundary } from '@tanstack/react-query'
import { Link, useRouter } from '@tanstack/react-router'

import { Heading, InkButton, Marker, Text } from '@/ui/components/atoms'
import { Flex } from '@/ui/components/primitives'

import styles from './ErrorPage.module.css'
import { InkFlood } from './InkFlood'

export function ErrorPage() {
	const router = useRouter()
	const { reset: resetFailedQueries } = useQueryErrorResetBoundary()

	const retry = () => {
		resetFailedQueries()
		router.invalidate()
	}

	return (
		<main className={styles.root}>
			<InkFlood className={styles.flood} />
			<Flex className={styles.message} vertical align="center" gap="lg">
				<Flex vertical align="center" gap="sm">
					<Heading level={1}>
						We spilled the <Marker>ink</Marker>
					</Heading>
					<Text size="lg" muted>
						Something broke on our side, not yours. Give it another try.
					</Text>
				</Flex>
				<Flex wrap justify="center">
					<InkButton className={styles.retry} variant="inverse" size="lg" onClick={retry}>
						Mop it up and retry
					</InkButton>
					<InkButton size="lg" asChild>
						<Link to="/">Go home</Link>
					</InkButton>
				</Flex>
			</Flex>
		</main>
	)
}
