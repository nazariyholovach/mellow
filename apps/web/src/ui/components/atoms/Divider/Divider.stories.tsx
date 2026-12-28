import { Text } from '@/ui/components/atoms'
import { Flex } from '@/ui/components/primitives'
import preview from '#storybook/preview'

import { Divider } from './Divider'

const meta = preview.meta({
	component: Divider,
	render: args => (
		<Flex vertical={!args.vertical}>
			<Text>Lorem ipsum dolar is amet.</Text>
			<Divider {...args} />
			<Text>Lesson</Text>
		</Flex>
	),
})

export const Pencil = meta.story()
export const Dashed = meta.story({ args: { variant: 'dashed' } })
export const Dotted = meta.story({ args: { variant: 'dotted' } })
export const WithLabel = meta.story({ args: { label: 'or' } })
export const Vertical = meta.story({ args: { vertical: true } })
