import { useState } from 'react'

import { unknownError } from '@/lib/errors'
import { FieldError } from '@/ui/components/atoms'

type Props = {
	code?: string
	messages: Record<string, string>
	isPending: boolean
}

export function RequestError({ code, messages, isPending }: Props) {
	const [shownCode, setShownCode] = useState(code)

	// Keeps the last error while a new request is running, so the form does not jump
	if (!isPending && code !== shownCode) {
		setShownCode(code)
	}

	return (
		shownCode && (
			<FieldError role="alert">{Object.hasOwn(messages, shownCode) ? messages[shownCode] : unknownError}</FieldError>
		)
	)
}
