import type { ComponentProps } from 'react'
import { clsx } from 'clsx'

import styles from './Label.module.css'

export function Label({ className, ...props }: ComponentProps<'label'>) {
	return <label className={clsx(styles.root, className)} {...props} />
}
