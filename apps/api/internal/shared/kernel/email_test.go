package kernel

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewEmail(t *testing.T) {
	t.Run("should create email from valid string", func(t *testing.T) {
		email, err := NewEmail("user@example.com")

		require.NoError(t, err)
		assert.Equal(t, "user@example.com", email.String())
	})

	t.Run("should normalize uppercase string to lowercase", func(t *testing.T) {
		email, err := NewEmail("User@Example.COM")

		require.NoError(t, err)
		assert.Equal(t, "user@example.com", email.String())
	})

	t.Run("should trim surrounding whitespace", func(t *testing.T) {
		email, err := NewEmail("  user@example.com\n")

		require.NoError(t, err)
		assert.Equal(t, "user@example.com", email.String())
	})

	t.Run("should create equal emails from differently cased strings", func(t *testing.T) {
		email1, err := NewEmail("user@example.com")
		require.NoError(t, err)

		email2, err := NewEmail("USER@example.com")
		require.NoError(t, err)

		assert.Equal(t, email1, email2)
	})

	t.Run("should accept quoted local part containing whitespace", func(t *testing.T) {
		email, err := NewEmail(`"a b"@example.com`)

		require.NoError(t, err)
		assert.Equal(t, `"a b"@example.com`, email.String())
	})

	t.Run("should return error for invalid emails", func(t *testing.T) {
		invalidEmails := map[string]string{
			"empty string":        "",
			"missing at sign":     "user.example.com",
			"missing local part":  "@example.com",
			"missing domain":      "user@",
			"address with name":   "User <user@example.com>",
			"address in brackets": "<user@example.com>",
			"empty comment":       "user@example.com ()",
			"blank comment":       "user@example.com(  )",
			"space after at sign": "user@ example.com",
			"group syntax":        "group: user@example.com;",
			"several addresses":   "user@example.com, other@example.com",
			"too long":            strings.Repeat("a", maxEmailLength) + "@example.com",
		}

		for name, val := range invalidEmails {
			t.Run(name, func(t *testing.T) {
				email, err := NewEmail(val)

				assert.ErrorIs(t, err, ErrInvalidEmail)
				assert.Equal(t, Email{}, email)
			})
		}
	})
}
