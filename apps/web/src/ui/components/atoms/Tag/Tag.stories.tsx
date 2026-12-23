import preview from '#storybook/preview'

import { Tag } from './Tag'

const meta = preview.meta({
	component: Tag,
	args: { children: 'Draft' },
})

export const Soft = meta.story()
export const Solid = meta.story({ args: { variant: 'solid' } })
