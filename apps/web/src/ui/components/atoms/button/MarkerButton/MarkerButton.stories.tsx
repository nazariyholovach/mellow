import preview from '#storybook/preview'

import { MarkerButton } from './MarkerButton'

const meta = preview.meta({
	component: MarkerButton,
	args: { children: 'Learn how it works' },
})

export const Default = meta.story()
export const Disabled = meta.story({ args: { disabled: true } })
