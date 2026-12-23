import { Tag, Text } from '@/ui/components/atoms'
import preview from '#storybook/preview'

import { Flex } from './Flex'

const meta = preview.meta({
	component: Flex,
	args: {
		children: ['Draft', 'Lesson', 'Architecture'].map(name => <Tag key={name}>{name}</Tag>),
	},
})

export const Horizontal = meta.story()
export const Vertical = meta.story({ args: { vertical: true, align: 'start' } })
export const Wrap = meta.story({ args: { wrap: true, gap: 'xs', style: { width: '12rem' } } })
export const Inline = meta.story({
	args: { inline: true },
	render: args => (
		<Text as="div">
			Tagged <Flex {...args} /> by Anna
		</Text>
	),
})
