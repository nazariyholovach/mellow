import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import { SketchBorder } from '@/ui/components/primitives'

import styles from './TapedPaper.module.css'

type Props = ComponentProps<'div'> & {
	rotation?: number
}

export function TapedPaper({ rotation = 1.6, className, style, children, ...props }: Props): ReactElement {
	return (
		<div className={clsx(styles.root, className)} style={{ rotate: `${rotation}deg`, ...style }} {...props}>
			<SketchBorder className={styles.border} />
			<span className={styles.tape} aria-hidden />
			<span className={styles.tape} aria-hidden />
			{children}
		</div>
	)
}
