import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import styles from './FieldError.module.css'

export function FieldError({ className, ...props }: ComponentProps<'p'>): ReactElement {
	return <p className={clsx(styles.root, className)} {...props} />
}
