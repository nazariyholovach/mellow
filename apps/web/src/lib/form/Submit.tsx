import type { ButtonHTMLAttributes, ReactElement } from 'react'
import { Slot } from 'radix-ui'

import { useFormContext } from './context'

const ButtonSlot = Slot.createSlot<HTMLButtonElement, ButtonHTMLAttributes<HTMLButtonElement>>('Submit')

type Props = {
	isPending: boolean
	children: ReactElement
}

export function Submit({ isPending, children }: Props) {
	const form = useFormContext()

	return (
		<form.Subscribe selector={state => state.isSubmitting}>
			{isSubmitting => (
				<ButtonSlot type="submit" disabled={isSubmitting || isPending}>
					{children}
				</ButtonSlot>
			)}
		</form.Subscribe>
	)
}
