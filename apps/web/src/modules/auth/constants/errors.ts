import { commonErrors } from '@/lib/errors'

export const authErrors: Record<string, string> = {
	...commonErrors,
	EMAIL_TAKEN: 'This email already has an account',
	INVALID_EMAIL: 'That doesn’t look like an email',
	INVALID_CREDENTIALS: 'Wrong email or password',
	PASSWORD_TOO_SHORT: 'Use at least 8 characters for the password',
	PASSWORD_TOO_LONG: 'Use at most 128 characters for the password',
	PASSWORD_INVALID_CHARACTER: 'Use only latin letters, digits, symbols and spaces for the password',
	INVALID_VERIFICATION_CODE: 'That code didn’t work. Check it or get a new one',
	INVALID_OAUTH_STATE: 'That sign-in has expired, please try again',
	OAUTH_EMAIL_NOT_VERIFIED: 'Verify the email of that account first, then try again',
	access_denied: 'Sign-in was cancelled',
	RESEND_COOLDOWN_ACTIVE: 'A code was sent recently, please wait before getting a new one',
}
