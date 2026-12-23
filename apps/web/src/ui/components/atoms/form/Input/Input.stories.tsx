import { Search } from 'lucide-react'

import { Kbd } from '@/ui/components/atoms/Kbd/Kbd'
import preview from '#storybook/preview'

import { Input } from './Input'

const meta = preview.meta({
	component: Input,
	args: {
		'aria-label': 'Search boards',
		placeholder: 'Search boards',
		start: <Search size={18} />,
		end: <Kbd keys={['⌘', 'K']} />,
	},
})

export const Default = meta.story()
export const Disabled = meta.story({ args: { disabled: true } })
export const Invalid = meta.story({ args: { 'aria-invalid': true } })
