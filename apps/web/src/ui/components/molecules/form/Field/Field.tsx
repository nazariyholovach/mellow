import { type ReactElement, type ReactNode, useId } from 'react'
import { clsx } from 'clsx'
import { Slot } from 'radix-ui'

import { FieldError, Label } from '@/ui/components/atoms'

import styles from './Field.module.css'

type Props = {
	label?: ReactNode
	error?: ReactNode
	className?: string
	children: ReactElement
}

export function Field({ label, error, className, children }: Props): ReactElement {
	const id = useId()
	const controlId = `${id}-control`
	const labelId = `${id}-label`
	const errorId = `${id}-error`

	return (
		<div className={clsx(styles.root, className)}>
			{label && (
				<Label id={labelId} htmlFor={controlId}>
					{label}
				</Label>
			)}
			<Slot.Root
				id={controlId}
				aria-labelledby={label ? labelId : undefined}
				aria-invalid={error ? true : undefined}
				aria-describedby={error ? errorId : undefined}
			>
				{children}
			</Slot.Root>
			{error && <FieldError id={errorId}>{error}</FieldError>}
		</div>
	)
}
