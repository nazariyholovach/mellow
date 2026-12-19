import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import { SketchBorder } from '@/ui/components/atoms/sketch/SketchBorder/SketchBorder'
import type { Size } from '@/ui/styles/tokens/sizes'
import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './ChalkButton.module.css'

type Props = ComponentProps<'button'> & {
	variant?: 'filled' | 'outline'
	tone?: Tone
	size?: Size
}

export function ChalkButton({
	variant = 'filled',
	tone = 'pink',
	size = 'md',
	type = 'button',
	className,
	children,
	...props
}: Props): ReactElement {
	return (
		<button
			className={clsx(styles.root, className)}
			data-variant={variant}
			data-tone={tone}
			data-size={size}
			type={type}
			{...props}
		>
			<SketchBorder className={styles.border} />
			<span className={styles.dot} aria-hidden />
			<span className={styles.label}>{children}</span>
		</button>
	)
}
