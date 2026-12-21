import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import { SketchBorder } from '@/ui/components/atoms/SketchBorder/SketchBorder'

import styles from './Textarea.module.css'

export function Textarea({ className, ...props }: ComponentProps<'textarea'>): ReactElement {
	return (
		<label className={clsx(styles.root, className)}>
			<SketchBorder className={styles.border} />
			<textarea className={styles.textarea} {...props} />
		</label>
	)
}
