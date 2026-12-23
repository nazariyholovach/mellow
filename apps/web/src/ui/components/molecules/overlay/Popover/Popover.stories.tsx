import { InkButton, Text } from '@/ui/components/atoms'
import preview from '#storybook/preview'

import { Popover } from './Popover'

const meta = preview.meta({
	component: Popover,
	args: {
		trigger: <InkButton>Open</InkButton>,
		children: <Text>Everyone in the lesson can see this board.</Text>,
	},
})

export const Default = meta.story()
