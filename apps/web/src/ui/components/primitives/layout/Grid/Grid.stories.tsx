import { Alert } from '@/ui/components/molecules'
import preview from '#storybook/preview'

import { Grid } from './Grid'

const meta = preview.meta({
	component: Grid,
	parameters: { layout: 'padded' },
	args: {
		children: ['Anna', 'Jon', 'Mia', 'Leo', 'Ivy', 'Sam'].map(name => <Alert key={name} title={`${name} joined`} />),
	},
})

export const Columns = meta.story({ args: { columns: 3 } })
export const MinColumnWidth = meta.story({ args: { minColumnWidth: '14rem', gap: 'lg' } })
