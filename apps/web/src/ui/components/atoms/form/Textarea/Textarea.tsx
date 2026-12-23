import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import { SketchBorder } from '@/ui/components/primitives'

import styles from './Textarea.module.css'

export function Textarea({ rows = 4, className, ...props }: ComponentProps<'textarea'>): ReactElement {
	return (
		<label className={clsx(styles.root, className)}>
			<SketchBorder className={styles.border} />
			<textarea rows={rows} className={styles.textarea} {...props} />
		</label>
	)
}
