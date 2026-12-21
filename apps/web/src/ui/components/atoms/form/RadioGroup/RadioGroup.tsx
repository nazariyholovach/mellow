import type { ComponentProps, ReactElement } from 'react'
import { clsx } from 'clsx'
import { RadioGroup as RadioGroupPrimitive } from 'radix-ui'

import { SketchBorder } from '@/ui/components/atoms/SketchBorder/SketchBorder'

import styles from './RadioGroup.module.css'

export function RadioGroup({
	className,
	...props
}: ComponentProps<typeof RadioGroupPrimitive.Root>): ReactElement {
	return <RadioGroupPrimitive.Root className={clsx(styles.root, className)} {...props} />
}

export function Radio({
	className,
	children,
	...props
}: ComponentProps<typeof RadioGroupPrimitive.Item>): ReactElement {
	return (
		<label className={clsx(styles.option, className)}>
			<RadioGroupPrimitive.Item className={styles.ring} {...props}>
				<SketchBorder className={styles.border} />
				<RadioGroupPrimitive.Indicator className={styles.dot} forceMount />
			</RadioGroupPrimitive.Item>
			{children}
		</label>
	)
}
