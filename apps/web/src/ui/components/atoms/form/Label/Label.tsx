import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import styles from './Label.module.css'

export function Label({ className, ...props }: ComponentProps<'label'>): ReactElement {
	return <label className={clsx(styles.root, className)} {...props} />
}
