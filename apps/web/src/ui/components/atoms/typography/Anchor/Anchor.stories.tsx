import preview from '#storybook/preview'

import { Anchor } from './Anchor'

const meta = preview.meta({
	component: Anchor,
	args: { to: '.', children: 'Create an account' },
})

export const Default = meta.story()
