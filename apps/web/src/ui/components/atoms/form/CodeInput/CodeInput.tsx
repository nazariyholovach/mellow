import type { ComponentProps } from 'react'
import { clsx } from 'clsx'

import { SketchBorder } from '@/ui/components/primitives'

import styles from './CodeInput.module.css'

type Props = Omit<ComponentProps<'input'>, 'value' | 'defaultValue' | 'onChange' | 'maxLength'> & {
	value: string
	onValueChange: (value: string) => void
	length?: number
}

export function CodeInput({ value, onValueChange, length = 6, className, ...props }: Props) {
	const activeIndex = Math.min(value.length, length - 1)

	return (
		<label className={clsx(styles.root, className)}>
			<input
				className={styles.input}
				inputMode="numeric"
				autoComplete="one-time-code"
				value={value}
				onChange={event => onValueChange(event.target.value.replace(/\D/g, '').slice(0, length))}
				{...props}
			/>
			{Array.from({ length }, (_, index) => (
				<span key={index} className={clsx(styles.cell, index === activeIndex && styles.active)} aria-hidden>
					<SketchBorder className={styles.border} />
					{value[index]}
				</span>
			))}
		</label>
	)
}
