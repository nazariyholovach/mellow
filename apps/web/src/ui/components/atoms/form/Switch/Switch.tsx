import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'
import { Switch as SwitchPrimitive } from 'radix-ui'

import { SketchBorder } from '@/ui/components/primitives'

import styles from './Switch.module.css'

export function Switch({ className, ...props }: ComponentProps<typeof SwitchPrimitive.Root>): ReactElement {
	return (
		<SwitchPrimitive.Root className={clsx(styles.root, className)} {...props}>
			<SketchBorder className={styles.border} roughness={0.5} />
			<SwitchPrimitive.Thumb className={styles.thumb} />
		</SwitchPrimitive.Root>
	)
}
