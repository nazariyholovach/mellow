import preview from '#storybook/preview'

import { Switch } from './Switch'

const meta = preview.meta({
	component: Switch,
})

export const Default = meta.story()
export const Disabled = meta.story({ args: { disabled: true } })
export const Invalid = meta.story({ args: { 'aria-invalid': true } })
