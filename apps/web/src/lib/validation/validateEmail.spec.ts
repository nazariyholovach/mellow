import { describe, expect, it } from 'vitest'

import { validateEmail } from './validateEmail'

describe('validateEmail', () => {
	it.each(['anna@school.edu', 'anna.b+boards@mail.school.edu'])('accepts %s', email => {
		expect(validateEmail(email)).toBeUndefined()
	})

	it.each(['', 'anna', 'anna@', '@school.edu', 'anna@school', 'anna b@school.edu', 'anna@@school.edu'])(
		'rejects "%s"',
		email => {
			expect(validateEmail(email)).toBeDefined()
		},
	)
})
