import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import { SketchBorder } from '@/ui/components/atoms/SketchBorder/SketchBorder'
import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './Tag.module.css'

type Props = ComponentProps<'span'> & {
	variant?: 'soft' | 'solid'
	tone?: Tone
}

export function Tag({
	variant = 'soft',
	tone = 'pink',
	className,
	children,
	...props
}: Props): ReactElement {
	return (
		<span
			className={clsx(styles.root, className)}
			data-variant={variant}
			data-tone={tone}
			{...props}
		>
			<SketchBorder className={styles.border} />
			{children}
		</span>
	)
}
