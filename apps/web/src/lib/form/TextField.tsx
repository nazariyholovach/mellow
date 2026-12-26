import type { ComponentProps } from 'react'
import { useSelector } from '@tanstack/react-form'

import { Input } from '@/ui/components/atoms'
import { Field } from '@/ui/components/molecules'

import { useFieldContext } from './context'

type Props = ComponentProps<typeof Input> & {
	label: string
}

export function TextField({ label, ...props }: Props) {
	const field = useFieldContext<string>()
	const error = useSelector(field.store, state => state.meta.errors[0])

	return (
		<Field label={label} error={error}>
			<Input
				{...props}
				name={field.name}
				value={field.state.value}
				onChange={event => field.handleChange(event.target.value)}
				onBlur={field.handleBlur}
			/>
		</Field>
	)
}
