import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import styles from './CheckMark.module.css'

export function CheckMark({ className, ...props }: ComponentProps<'svg'>): ReactElement {
	return (
		<svg className={clsx(styles.root, className)} viewBox="0 0 24 24" aria-hidden {...props}>
			<path d="M5 12.5C6.8 13.8 8.2 15.6 9.4 17.6C11.8 12.6 15.2 8.6 19.2 6" />
		</svg>
	)
}
