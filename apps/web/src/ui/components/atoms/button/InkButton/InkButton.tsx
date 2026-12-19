import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import { SketchBorder } from '@/ui/components/atoms/sketch/SketchBorder/SketchBorder'
import type { Size } from '@/ui/styles/tokens/sizes'
import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './InkButton.module.css'

type Props = ComponentProps<'button'> & {
	variant?: 'fill' | 'inverse'
	tone?: Tone
	size?: Size
}

export function InkButton({
	variant = 'fill',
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
			<span className={styles.ink} aria-hidden>
				<span className={styles.fill} />
			</span>
			<SketchBorder className={styles.border} />
			{children}
		</button>
	)
}
