import { type ComponentProps, type CSSProperties, type ReactElement, useState } from 'react'
import { clsx } from 'clsx'

import type { Size } from '@/ui/styles/tokens/sizes'

import styles from './Avatar.module.css'
import { type Critter, critters, ink } from './critters'

export type { Critter }

const maxBlinkDelay = 6

type Props = Omit<ComponentProps<'span'>, 'children'> & {
	critter: Critter
	size?: Size
}

export function Avatar({ critter, size = 'md', className, style, ...props }: Props): ReactElement {
	const [blinkDelay] = useState(() => `${(-Math.random() * maxBlinkDelay).toFixed(2)}s`)
	const { label, background, drawing } = critters[critter]

	return (
		<span
			role="img"
			aria-label={label}
			className={clsx(styles.root, className)}
			style={{ '--blink-delay': blinkDelay, backgroundColor: background, ...style } as CSSProperties}
			data-size={size}
			{...props}
		>
			<svg className={styles.drawing} viewBox="0 0 40 40" color={ink} aria-hidden>
				{drawing}
			</svg>
		</span>
	)
}
