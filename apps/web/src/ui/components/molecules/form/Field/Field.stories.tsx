import { Input } from '@/ui/components/atoms'
import preview from '#storybook/preview'

import { Field } from './Field'

const meta = preview.meta({
	component: Field,
	args: {
		label: 'Email',
		children: <Input type="email" placeholder="you@mellow.app" />,
	},
})

export const Default = meta.story()
export const Invalid = meta.story({ args: { error: 'Enter a full email address' } })
