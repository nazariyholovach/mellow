import { useState } from 'react'
import { fn } from 'storybook/test'

import preview from '#storybook/preview'

import { CodeInput } from './CodeInput'

const meta = preview.meta({
	component: CodeInput,
	args: { 'aria-label': '6-digit code', value: '482', onValueChange: fn() },
	render: function Render({ value: initialValue, ...args }) {
		const [value, setValue] = useState(initialValue)

		return <CodeInput {...args} value={value} onValueChange={setValue} />
	},
})

export const Default = meta.story()
export const Disabled = meta.story({ args: { disabled: true } })
export const Invalid = meta.story({ args: { 'aria-invalid': true } })
