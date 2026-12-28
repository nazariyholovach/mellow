import { useState } from 'react'

import { unknownError } from '@/lib/errors'
import { FieldError } from '@/ui/components/atoms'

type Props = {
	error: { code: string } | null
	messages: Record<string, string>
	isPending: boolean
}

export function RequestError({ error, messages, isPending }: Props) {
	const [shownError, setShownError] = useState(error)

	// Keeps the last error while a new request is running, so the form does not jump
	if (!isPending && error !== shownError) {
		setShownError(error)
	}

	return shownError && <FieldError role="alert">{messages[shownError.code] ?? unknownError}</FieldError>
}
