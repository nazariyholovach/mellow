import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'
import { ArrowRight } from 'lucide-react'

import type { Size } from '@/ui/styles/tokens/sizes'
import type { Tone } from '@/ui/styles/tokens/tones'

import styles from './MarkerButton.module.css'

type Props = ComponentProps<'button'> & {
	tone?: Tone
	size?: Size
}

export function MarkerButton({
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
			data-tone={tone}
			data-size={size}
			type={type}
			{...props}
		>
			<span className={styles.label}>{children}</span>
			<ArrowRight className={styles.arrow} size={16} />
		</button>
	)
}
