import type { ComponentProps } from 'react'
import { clsx } from 'clsx'

import { Critter, type CritterName, critters } from '@/ui/components/primitives'
import type { Size } from '@/ui/styles/tokens/sizes'

import styles from './Avatar.module.css'

type Props = Omit<ComponentProps<'span'>, 'children'> & {
	critter: CritterName
	size?: Size
}

export function Avatar({ critter, size = 'md', className, style, ...props }: Props) {
	const { label, background } = critters[critter]

	return (
		<span
			role="img"
			aria-label={label}
			className={clsx(styles.root, className)}
			style={{ backgroundColor: background, ...style }}
			data-size={size}
			{...props}
		>
			<svg className={styles.drawing} viewBox="0 0 40 40" aria-hidden>
				<Critter name={critter} />
			</svg>
		</span>
	)
}
