import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'
import { Checkbox as CheckboxPrimitive } from 'radix-ui'

import { SketchBorder } from '@/ui/components/atoms/SketchBorder/SketchBorder'

import styles from './Checkbox.module.css'

export function Checkbox({
	className,
	children,
	...props
}: ComponentProps<typeof CheckboxPrimitive.Root>): ReactElement {
	return (
		<label className={clsx(styles.root, className)}>
			<CheckboxPrimitive.Root className={styles.box} {...props}>
				<SketchBorder className={styles.border} />
				<CheckboxPrimitive.Indicator asChild forceMount>
					<svg className={styles.check} viewBox="0 0 24 24" aria-hidden>
						<path d="M5 12.5C6.8 13.8 8.2 15.6 9.4 17.6C11.8 12.6 15.2 8.6 19.2 6" />
					</svg>
				</CheckboxPrimitive.Indicator>
			</CheckboxPrimitive.Root>
			{children}
		</label>
	)
}
