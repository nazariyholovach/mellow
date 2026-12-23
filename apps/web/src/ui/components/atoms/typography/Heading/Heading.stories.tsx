import preview from '#storybook/preview'

import { Heading } from './Heading'

const meta = preview.meta({
	component: Heading,
	args: { level: 1, children: 'Payment flow' },
})

export const Level1 = meta.story()
export const Level2 = meta.story({ args: { level: 2 } })
export const Level3 = meta.story({ args: { level: 3 } })
export const Level4 = meta.story({ args: { level: 4 } })
export const Ellipsis = meta.story({ args: { ellipsis: true, style: { width: '14rem' } } })
