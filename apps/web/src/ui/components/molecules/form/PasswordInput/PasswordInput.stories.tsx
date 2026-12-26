import preview from '#storybook/preview'

import { PasswordInput } from './PasswordInput'

const meta = preview.meta({
	component: PasswordInput,
	args: { placeholder: '8 characters or more' },
})

export const Default = meta.story()
export const Disabled = meta.story({ args: { disabled: true } })
export const Invalid = meta.story({ args: { 'aria-invalid': true } })
