import preview from '#storybook/preview'

import { InkButton } from './InkButton'

const meta = preview.meta({
	component: InkButton,
	args: { children: 'Share board' },
})

export const Fill = meta.story()
export const Inverse = meta.story({ args: { variant: 'inverse' } })
export const Disabled = meta.story({ args: { disabled: true } })
export const Loading = meta.story({ args: { isLoading: true } })
