import preview from '#storybook/preview'

import { Kbd } from './Kbd'

const meta = preview.meta({
	component: Kbd,
	args: { keys: ['⌘', 'Z'] },
})

export const Combo = meta.story()
export const Single = meta.story({ args: { keys: ['Esc'] } })
