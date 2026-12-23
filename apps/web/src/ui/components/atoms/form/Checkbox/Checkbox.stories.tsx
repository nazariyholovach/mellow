import preview from '#storybook/preview'

import { Checkbox } from './Checkbox'

const meta = preview.meta({
	component: Checkbox,
	args: { children: 'Comments' },
})

export const Default = meta.story()
export const Indeterminate = meta.story({ args: { checked: 'indeterminate' } })
export const Disabled = meta.story({ args: { disabled: true } })
export const Invalid = meta.story({ args: { 'aria-invalid': true } })
