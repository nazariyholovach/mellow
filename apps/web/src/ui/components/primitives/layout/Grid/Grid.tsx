import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import type { Spacing } from '@/ui/styles/tokens/spacing'

import styles from './Grid.module.css'

type Props = ComponentProps<'div'> & {
	columns?: number
	minColumnWidth?: string
	gap?: Spacing
}

export function Grid({ columns = 1, minColumnWidth, gap = 'md', className, style, ...props }: Props): ReactElement {
	const gridTemplateColumns = minColumnWidth
		? `repeat(auto-fill, minmax(min(${minColumnWidth}, 100%), 1fr))`
		: `repeat(${columns}, minmax(0, 1fr))`

	return (
		<div className={clsx(styles.root, className)} style={{ gridTemplateColumns, ...style }} data-gap={gap} {...props} />
	)
}
