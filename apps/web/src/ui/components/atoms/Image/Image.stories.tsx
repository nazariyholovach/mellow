import preview from '#storybook/preview'

import { Image } from './Image'
import sample from './sample.png?image'

const meta = preview.meta({
	component: Image,
	args: { src: sample, alt: 'Sample diagram', width: 640 },
})

export const Default = meta.story()
