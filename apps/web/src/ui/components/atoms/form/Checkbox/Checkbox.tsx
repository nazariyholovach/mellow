import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'
import { Checkbox as CheckboxPrimitive } from 'radix-ui'

import { CheckMark, SketchBorder } from '@/ui/components/primitives'

import styles from './Checkbox.module.css'

export function Checkbox({
	className,
	children,
	...props
}: ComponentProps<typeof CheckboxPrimitive.Root>): ReactElement {
	return (
		<label className={clsx(styles.root, className)}>
			<CheckboxPrimitive.Root className={styles.box} {...props}>
				<SketchBorder className={styles.border} roughness={0.5} />
				<CheckboxPrimitive.Indicator asChild forceMount>
					<CheckMark className={styles.check} />
				</CheckboxPrimitive.Indicator>
			</CheckboxPrimitive.Root>
			{children}
		</label>
	)
}
