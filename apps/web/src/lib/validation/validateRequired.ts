export function validateRequired(value: string) {
	return value ? undefined : 'This field can’t be empty'
}
