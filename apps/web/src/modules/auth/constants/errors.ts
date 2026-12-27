import { commonErrors } from '@/lib/errors'

export const authErrors: Record<string, string> = {
	...commonErrors,
	EMAIL_TAKEN: 'This email already has an account',
	INVALID_EMAIL: 'That doesn’t look like an email',
	INVALID_CREDENTIALS: 'Wrong email or password',
	PASSWORD_TOO_SHORT: 'Use at least 8 characters for the password',
	PASSWORD_TOO_LONG: 'Use at most 128 characters for the password',
	PASSWORD_INVALID_CHARACTER: 'Use only latin letters, digits, symbols and spaces for the password',
}
