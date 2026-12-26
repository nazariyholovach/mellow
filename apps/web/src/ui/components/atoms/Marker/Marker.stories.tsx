import preview from '#storybook/preview'

import { Marker } from './Marker'

const meta = preview.meta({
	component: Marker,
	args: { children: 'drawing' },
})

export const Default = meta.story()
