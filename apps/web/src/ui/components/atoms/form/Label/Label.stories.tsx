import preview from '#storybook/preview'

import { Label } from './Label'

const meta = preview.meta({
	component: Label,
	args: { children: 'Board name' },
})

export const Default = meta.story()
