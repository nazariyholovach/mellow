import preview from '#storybook/preview'

import { Textarea } from './Textarea'

const meta = preview.meta({
	component: Textarea,
	args: { placeholder: 'What is this board about?' },
})

export const Default = meta.story()
export const Disabled = meta.story({ args: { disabled: true } })
export const Invalid = meta.story({ args: { 'aria-invalid': true } })
