import preview from '#storybook/preview'

import { ChalkButton } from './ChalkButton'

const meta = preview.meta({
	component: ChalkButton,
	args: { children: 'Start drawing' },
})

export const Filled = meta.story()
export const Outline = meta.story({ args: { variant: 'outline' } })
export const Disabled = meta.story({ args: { disabled: true } })
export const Loading = meta.story({ args: { isLoading: true } })
