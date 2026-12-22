import preview from '#storybook/preview'

import { Segment, SegmentedControl } from './SegmentedControl'

const meta = preview.meta({
	component: SegmentedControl,
	args: { defaultValue: 'week', 'aria-label': 'Period' },
	render: args => (
		<SegmentedControl {...args}>
			<Segment value="day">Day</Segment>
			<Segment value="week">Week</Segment>
			<Segment value="month">Month</Segment>
		</SegmentedControl>
	),
})

export const Default = meta.story()
export const Disabled = meta.story({ args: { disabled: true } })
