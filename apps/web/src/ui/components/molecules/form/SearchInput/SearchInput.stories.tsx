import { Kbd } from '@/ui/components/atoms'
import preview from '#storybook/preview'

import { SearchInput } from './SearchInput'

const meta = preview.meta({
	component: SearchInput,
	args: { placeholder: 'Search boards' },
})

export const Default = meta.story()
export const WithShortcut = meta.story({ args: { end: <Kbd keys={['⌘', 'K']} /> } })
export const Disabled = meta.story({ args: { disabled: true } })
