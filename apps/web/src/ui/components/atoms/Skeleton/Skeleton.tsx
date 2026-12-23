import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import { SketchBorder } from '@/ui/components/primitives'
import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './Skeleton.module.css'

type Props = ComponentProps<'span'> & {
	variant?: 'text' | 'block' | 'circle'
	tone?: Tone
}

export function Skeleton({ variant = 'text', tone = 'pink', className, ...props }: Props): ReactElement {
	return (
		<span className={clsx(styles.root, className)} data-variant={variant} data-tone={tone} aria-hidden {...props}>
			<SketchBorder className={styles.border} roughness={1.2} />
		</span>
	)
}
