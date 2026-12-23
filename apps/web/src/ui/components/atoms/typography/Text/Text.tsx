import type { ComponentPropsWithoutRef, ReactElement } from 'react'
import { clsx } from 'clsx'

import type { Size } from '@/ui/styles/tokens/sizes'

import styles from './Text.module.css'

type Props = ComponentPropsWithoutRef<'p'> & {
	as?: 'p' | 'span' | 'div'
	variant?: 'body' | 'overline' | 'code' | 'hand'
	size?: Size
	strong?: boolean
	muted?: boolean
	ellipsis?: boolean
}

export function Text({
	as,
	variant = 'body',
	size = 'md',
	strong = false,
	muted = false,
	ellipsis = false,
	className,
	...props
}: Props): ReactElement {
	const Tag = as ?? (variant === 'code' ? 'code' : 'p')

	return (
		<Tag
			className={clsx(
				styles.root,
				styles[variant],
				strong && styles.strong,
				muted && styles.muted,
				ellipsis && styles.ellipsis,
				className,
			)}
			data-size={size}
			{...props}
		/>
	)
}
