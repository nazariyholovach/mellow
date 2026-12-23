import type { ComponentProps, FocusEvent, ReactElement, ReactNode } from 'react'
import { clsx } from 'clsx'

import styles from './ListRow.module.css'

type Props = ComponentProps<'div'> & {
	icon?: ReactNode
	end?: ReactNode
	danger?: boolean
}

export function ListRow({ icon, end, danger = false, className, children, ...props }: Props): ReactElement {
	return (
		<div className={clsx(styles.root, danger && styles.danger, className)} {...props}>
			{icon && <span className={styles.icon}>{icon}</span>}
			{children}
			{end && <span className={styles.end}>{end}</span>}
		</div>
	)
}

export function ListRows({ className, children, ...props }: ComponentProps<'div'>): ReactElement {
	const moveHighlight = ({ currentTarget, target }: FocusEvent<HTMLElement>): void => {
		const isInSubmenu = !currentTarget.contains(target)
		if (isInSubmenu) {
			return
		}

		currentTarget.style.setProperty('--row-top', `${target.offsetTop}px`)
		currentTarget.style.setProperty('--row-height', `${target.offsetHeight}px`)
	}

	return (
		<div className={clsx(styles.rows, className)} onFocus={moveHighlight} {...props}>
			<span className={styles.highlight} aria-hidden />
			{children}
		</div>
	)
}

export function ListLabel({ className, ...props }: ComponentProps<'div'>): ReactElement {
	return <div className={clsx(styles.label, className)} {...props} />
}
