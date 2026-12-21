import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'

import { SketchBorder } from '@/ui/components/atoms/SketchBorder/SketchBorder'

import styles from './Kbd.module.css'

type Props = Omit<ComponentProps<'kbd'>, 'children'> & {
	keys: string[]
}

export function Kbd({ keys, className, ...props }: Props): ReactElement {
	return (
		<kbd className={clsx(styles.root, className)} {...props}>
			{keys.map(key => (
				<kbd key={key} className={styles.key}>
					<SketchBorder className={styles.border} roughness={0.2} />
					{key}
				</kbd>
			))}
		</kbd>
	)
}
