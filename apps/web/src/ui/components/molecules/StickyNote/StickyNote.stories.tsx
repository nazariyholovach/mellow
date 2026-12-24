import preview from '#storybook/preview'

import { StickyNote } from './StickyNote'

const meta = preview.meta({
	component: StickyNote,
	args: { children: 'add the webhook queue between payments and db' },
})

export const Default = meta.story()
export const WithTitle = meta.story({ args: { title: 'todo' } })
export const Tilted = meta.story({ args: { title: 'tip', rotation: 5 } })
