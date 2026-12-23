import preview from '#storybook/preview'

import { FieldError } from './FieldError'

const meta = preview.meta({
	component: FieldError,
	args: { children: 'Enter a full email address' },
})

export const Default = meta.story()
