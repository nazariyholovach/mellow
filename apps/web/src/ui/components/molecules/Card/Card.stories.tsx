import { Plus } from 'lucide-react'

import { Heading, Image, Tag, Text } from '@/ui/components/atoms'
import sample from '@/ui/components/atoms/Image/sample.png?image'
import { Flex } from '@/ui/components/primitives'
import preview from '#storybook/preview'

import { Card, CardBody, CardFooter, CardMedia } from './Card'

const meta = preview.meta({
	component: Card,
	args: {
		hoverable: true,
		style: { width: '21rem' },
		children: (
			<>
				<CardMedia>
					<Image src={sample} alt="" width={640} />
				</CardMedia>
				<CardBody>
					<Heading level={4}>Payment flow</Heading>
					<Text muted>How a payment gets to the database.</Text>
				</CardBody>
				<CardFooter>
					<Text muted>Edited 2m ago</Text>
					<Tag>Lesson</Tag>
				</CardFooter>
			</>
		),
	},
})

export const Vertical = meta.story()
export const TextOnly = meta.story({
	args: {
		children: (
			<>
				<CardBody>
					<Heading level={4}>Payment flow</Heading>
					<Text muted>How a payment gets to the database.</Text>
				</CardBody>
				<CardFooter>
					<Text muted>Edited 2m ago</Text>
					<Tag>Lesson</Tag>
				</CardFooter>
			</>
		),
	},
})

export const Tinted = meta.story({
	args: {
		tone: 'violet',
		children: (
			<CardBody>
				<Heading level={4}>System design</Heading>
				<Text>Queues, caches and load balancers.</Text>
			</CardBody>
		),
	},
})

export const Dashed = meta.story({
	args: {
		dashed: true,
		children: (
			<CardBody align="center" gap="xs">
				<Plus aria-hidden />
				<Heading level={4}>New board</Heading>
			</CardBody>
		),
	},
})

export const Horizontal = meta.story({
	args: {
		horizontal: true,
		style: { width: 'min(32rem, 90vw)' },
		children: (
			<>
				<CardMedia style={{ width: '40%' }}>
					<Image src={sample} alt="" width={640} />
				</CardMedia>
				<Flex vertical gap="xs">
					<CardBody>
						<Heading level={4}>Payment flow</Heading>
						<Text muted>How a payment gets to the database.</Text>
					</CardBody>
					<CardFooter>
						<Text muted>Edited 2m ago</Text>
						<Tag>Lesson</Tag>
					</CardFooter>
				</Flex>
			</>
		),
	},
})
