import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import type { Size } from '@/ui/styles/tokens/sizes'

import styles from './Logo.module.css'

type Props = Omit<ComponentProps<'span'>, 'children'> & {
	variant?: 'app' | 'night' | 'mark'
	size?: Size
	withName?: boolean
}

export function Logo({ variant = 'app', size = 'md', withName = false, className, ...props }: Props): ReactElement {
	return (
		<span className={clsx(styles.root, className)} data-variant={variant} data-size={size} {...props}>
			<span className={styles.icon}>
				<svg className={styles.glyph} viewBox="0 0 64 64" role="img" aria-label="Mellow" aria-hidden={withName}>
					<path d="M13 48V30c0-12 17-12 17 0v12c0-24 17-24 17-12v18" />
					<circle className={styles.dot} cx="53" cy="14" r="4.5" />
				</svg>
			</span>
			{withName && 'mellow'}
		</span>
	)
}
