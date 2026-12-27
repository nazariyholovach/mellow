import preview from '#storybook/preview'

import { Logo } from './Logo'

const meta = preview.meta({
	component: Logo,
	args: { variant: 'app', size: 'md' },
})

export const App = meta.story()
export const Night = meta.story({ args: { variant: 'night' } })
export const Mark = meta.story({ args: { variant: 'mark' } })
export const WithName = meta.story({
	args: { withName: true },
	render: args => (
		<div style={{ display: 'flex', flexWrap: 'wrap', gap: '2rem' }}>
			<Logo {...args} variant="app" />
			<Logo {...args} variant="night" />
			<Logo {...args} variant="mark" />
		</div>
	),
})
