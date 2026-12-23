import { Card, CardBody } from '@/ui/components/molecules'
import { Flex } from '@/ui/components/primitives'
import preview from '#storybook/preview'

import { Skeleton } from './Skeleton'

const meta = preview.meta({
	component: Skeleton,
	args: { style: { width: '16rem' } },
})

export const Text = meta.story()
export const Block = meta.story({ args: { variant: 'block', style: { width: '7rem' } } })
export const Circle = meta.story({ args: { variant: 'circle', style: undefined } })

export const LoadingCard = meta.story({
	render: () => (
		<Card style={{ width: '21rem' }}>
			<CardBody gap="sm">
				<Skeleton variant="block" style={{ height: 'auto', aspectRatio: '16 / 9' }} />
				<Skeleton style={{ width: '60%' }} />
				<Skeleton />
				<Flex align="center" gap="sm">
					<Skeleton variant="circle" />
					<Skeleton style={{ width: '40%' }} />
				</Flex>
			</CardBody>
		</Card>
	),
})
