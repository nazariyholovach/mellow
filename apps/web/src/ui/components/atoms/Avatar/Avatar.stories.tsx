import preview from '#storybook/preview'

import { Avatar, type Critter } from './Avatar'
import { critters } from './critters'

const meta = preview.meta({
	component: Avatar,
	args: { critter: 'dog', size: 'md' },
	render: args => (
		<div style={{ display: 'flex', gap: '0.75rem' }}>
			{(Object.keys(critters) as Critter[]).map(critter => (
				<Avatar key={critter} {...args} critter={critter} />
			))}
		</div>
	),
})

export const Default = meta.story()
