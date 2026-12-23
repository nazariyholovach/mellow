import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import styles from './CheckMark.module.css'

type Props = ComponentProps<'svg'> & {
	'data-state'?: string
}

export function CheckMark({ 'data-state': state, className, ...props }: Props): ReactElement {
	return (
		<svg className={clsx(styles.root, className)} viewBox="0 0 24 24" data-state={state} aria-hidden {...props}>
			<path
				d={
					state === 'indeterminate'
						? 'M5.5 12.4C9.5 11.4 14.5 13 18.5 11.8'
						: 'M5 12.5C6.8 13.8 8.2 15.6 9.4 17.6C11.8 12.6 15.2 8.6 19.2 6'
				}
			/>
		</svg>
	)
}
