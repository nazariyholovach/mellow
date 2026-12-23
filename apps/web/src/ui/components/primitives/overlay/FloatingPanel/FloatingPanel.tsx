import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import { SketchBorder } from '@/ui/components/primitives/SketchBorder/SketchBorder'

import styles from './FloatingPanel.module.css'

export function FloatingPanel({ className, children, ...props }: ComponentProps<'div'>): ReactElement {
	return (
		<div className={clsx(styles.root, className)} {...props}>
			<SketchBorder className={styles.border} />
			{children}
		</div>
	)
}
