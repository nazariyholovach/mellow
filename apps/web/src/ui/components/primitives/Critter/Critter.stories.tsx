import preview from '#storybook/preview'

import { Critter } from './Critter'

const meta = preview.meta({
	component: Critter,
	args: { name: 'cat' },
	render: args => (
		<svg width={240} viewBox="0 0 40 40" strokeWidth={1}>
			<Critter {...args} />
		</svg>
	),
})

export const Default = meta.story()
export const FollowsPointer = meta.story({ args: { followsPointer: true } })
