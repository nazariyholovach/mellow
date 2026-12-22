import preview from '#storybook/preview'

import { Radio, RadioGroup } from './RadioGroup'

const meta = preview.meta({
	component: RadioGroup,
	render: args => (
		<RadioGroup {...args}>
			<Radio value="dots">Dots</Radio>
			<Radio value="grid">Grid</Radio>
			<Radio value="blank">Blank</Radio>
		</RadioGroup>
	),
})

export const Default = meta.story()
export const Disabled = meta.story({ args: { disabled: true } })
export const Invalid = meta.story({ args: { 'aria-invalid': true } })
