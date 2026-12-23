import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'
import { RadioGroup as RadioGroupPrimitive } from 'radix-ui'

import styles from './SegmentedControl.module.css'

export function SegmentedControl({
	className,
	children,
	...props
}: ComponentProps<typeof RadioGroupPrimitive.Root>): ReactElement {
	return (
		<RadioGroupPrimitive.Root className={clsx(styles.root, className)} orientation="horizontal" {...props}>
			{children}
			<span className={styles.underline} aria-hidden />
		</RadioGroupPrimitive.Root>
	)
}

export function Segment({ className, ...props }: ComponentProps<typeof RadioGroupPrimitive.Item>): ReactElement {
	return <RadioGroupPrimitive.Item className={clsx(styles.segment, className)} {...props} />
}
