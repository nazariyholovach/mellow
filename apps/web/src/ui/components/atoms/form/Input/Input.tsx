import type { ComponentProps, ReactElement, ReactNode } from 'react'
import { clsx } from 'clsx'

import { SketchBorder } from '@/ui/components/primitives'

import styles from './Input.module.css'

type Props = ComponentProps<'input'> & {
	start?: ReactNode
	end?: ReactNode
}

export function Input({ start, end, className, ...props }: Props): ReactElement {
	return (
		<label className={clsx(styles.root, className)}>
			<SketchBorder className={styles.border} />
			{start}
			<input aria-label={props.placeholder} className={styles.input} {...props} />
			{end}
		</label>
	)
}
