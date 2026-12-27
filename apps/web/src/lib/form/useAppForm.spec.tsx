import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { useAppForm } from './useAppForm'

vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)

function TestForm() {
	const form = useAppForm({ defaultValues: { valid: '', invalid: '', alsoInvalid: '' } })

	return (
		<>
			<form.AppField name="valid">{field => <field.TextField label="" />}</form.AppField>
			<form.AppField name="invalid" validators={{ onDynamic: () => 'Error' }}>
				{field => <field.TextField label="" />}
			</form.AppField>
			<form.AppField name="alsoInvalid" validators={{ onDynamic: () => 'Error' }}>
				{field => <field.TextField label="" />}
			</form.AppField>
			<button onClick={() => form.handleSubmit()} />
		</>
	)
}

describe('useAppForm', () => {
	let root: Root
	let container: HTMLElement

	beforeEach(() => {
		container = document.body.appendChild(document.createElement('div'))
		root = createRoot(container)
		act(() => root.render(<TestForm />))
	})

	afterEach(() => {
		act(() => root.unmount())
		container.remove()
	})

	it('focuses the first invalid field on submit', async () => {
		await act(async () => container.querySelector('button')!.click())

		expect(document.activeElement).toBe(container.querySelector('[name="invalid"]'))
	})
})
