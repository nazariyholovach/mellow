import { type CritterName, critters } from '@/ui/components/primitives'
import preview from '#storybook/preview'

import { Avatar } from './Avatar'

const meta = preview.meta({
	component: Avatar,
	args: { critter: 'dog', size: 'md' },
	render: args => (
		<div style={{ display: 'flex', flexWrap: 'wrap', gap: '0.75rem' }}>
			{(Object.keys(critters) as CritterName[]).map(critter => (
				<Avatar key={critter} {...args} critter={critter} />
			))}
		</div>
	),
})

export const Default = meta.story()
