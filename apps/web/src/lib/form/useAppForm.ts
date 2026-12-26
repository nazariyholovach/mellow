import { createFormHook } from '@tanstack/react-form'

import { fieldContext, formContext } from './context'
import { PasswordField } from './PasswordField'
import { Submit } from './Submit'
import { TextField } from './TextField'

export const { useAppForm } = createFormHook({
	fieldContext,
	formContext,
	fieldComponents: { TextField, PasswordField },
	formComponents: { Submit },
})
