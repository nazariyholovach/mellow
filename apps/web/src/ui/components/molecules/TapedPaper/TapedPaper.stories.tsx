import { Text } from '@/ui/components/atoms'
import preview from '#storybook/preview'

import { TapedPaper } from './TapedPaper'

const meta = preview.meta({
	component: TapedPaper,
	args: {
		style: { width: '24rem' },
		children: <Text>Queues, caches and load balancers.</Text>,
	},
})

export const Default = meta.story()
