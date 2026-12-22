import preview from '#storybook/preview'

import { Text } from './Text'

const meta = preview.meta({
	component: Text,
	args: { children: 'Draw your first board, or start from a template.' },
})

export const Body = meta.story()
export const Strong = meta.story({ args: { strong: true } })
export const Muted = meta.story({ args: { muted: true } })
export const Overline = meta.story({ args: { variant: 'overline', children: 'Permission' } })
export const Hand = meta.story({ args: { variant: 'hand', children: 'Add the webhook queue' } })
export const Ellipsis = meta.story({ args: { ellipsis: true, style: { width: '12rem' } } })
export const Code = meta.story({
	render: () => (
		<Text>
			Run <Text variant="code">make storybook</Text> to preview it.
		</Text>
	),
})
