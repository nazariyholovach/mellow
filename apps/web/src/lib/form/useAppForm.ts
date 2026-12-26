import { createFormHook, revalidateLogic } from '@tanstack/react-form'

import { fieldContext, formContext } from './context'
import { PasswordField } from './PasswordField'
import { Submit } from './Submit'
import { TextField } from './TextField'

const { useAppForm: useBaseForm } = createFormHook({
	fieldContext,
	formContext,
	fieldComponents: { TextField, PasswordField },
	formComponents: { Submit },
})

const focusFirstInvalidField = () => document.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus()

export const useAppForm: typeof useBaseForm = options =>
	useBaseForm({
		validationLogic: revalidateLogic(),
		onSubmitInvalid: focusFirstInvalidField,
		...options,
	})
