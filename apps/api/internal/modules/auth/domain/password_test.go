package domain

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPassword(t *testing.T) {
	t.Run("should accept password of minimum length", func(t *testing.T) {
		raw := strings.Repeat("a", MinPasswordLength)

		password, err := NewPassword(raw)

		require.NoError(t, err)
		assert.Equal(t, raw, password.Plaintext())
	})

	t.Run("should accept password of maximum length", func(t *testing.T) {
		raw := strings.Repeat("a", MaxPasswordLength)

		password, err := NewPassword(raw)

		require.NoError(t, err)
		assert.Equal(t, raw, password.Plaintext())
	})

	t.Run("should accept latin letters, digits and symbols", func(t *testing.T) {
		raw := `Aa1!"#$%&'()*+,-./:;<=>?@[\]^_{|}~` + "`"

		password, err := NewPassword(raw)

		require.NoError(t, err)
		assert.Equal(t, raw, password.Plaintext())
	})

	t.Run("should keep inner spaces", func(t *testing.T) {
		password, err := NewPassword("correct horse battery")

		require.NoError(t, err)
		assert.Equal(t, "correct horse battery", password.Plaintext())
	})

	t.Run("should trim edge whitespace", func(t *testing.T) {
		for _, raw := range []string{
			"     password123     ",
			" password123",
			"password123 ",
			"\tpassword123",
			"password123\n",
		} {
			password, err := NewPassword(raw)

			require.NoError(t, err, raw)
			assert.Equal(t, "password123", password.Plaintext(), raw)
		}
	})

	t.Run("should return error for password shorter than minimum", func(t *testing.T) {
		password, err := NewPassword(strings.Repeat("a", MinPasswordLength-1))

		assert.ErrorIs(t, err, ErrPasswordTooShort)
		assert.Equal(t, Password{}, password)
	})

	t.Run("should return error for empty password", func(t *testing.T) {
		password, err := NewPassword("")

		assert.ErrorIs(t, err, ErrPasswordTooShort)
		assert.Equal(t, Password{}, password)
	})

	t.Run("should check length after trimming", func(t *testing.T) {
		password, err := NewPassword("  " + strings.Repeat("a", MinPasswordLength-1) + "  ")

		assert.ErrorIs(t, err, ErrPasswordTooShort)
		assert.Equal(t, Password{}, password)
	})

	t.Run("should return error for whitespace-only password", func(t *testing.T) {
		password, err := NewPassword(strings.Repeat(" ", MinPasswordLength))

		assert.ErrorIs(t, err, ErrPasswordTooShort)
		assert.Equal(t, Password{}, password)
	})

	t.Run("should return error for password longer than maximum", func(t *testing.T) {
		password, err := NewPassword(strings.Repeat("a", MaxPasswordLength+1))

		assert.ErrorIs(t, err, ErrPasswordTooLong)
		assert.Equal(t, Password{}, password)
	})

	t.Run("should return error for non-latin or control characters", func(t *testing.T) {
		for _, raw := range []string{
			"пароль12345",
			"password12é",
			"password12🔑",
			"pass\tword12",
			"pass\x00word12",
			"password12 x",
		} {
			password, err := NewPassword(raw)

			assert.ErrorIs(t, err, ErrPasswordInvalidCharacter, raw)
			assert.Equal(t, Password{}, password, raw)
		}
	})
}

func TestNormalizePassword(t *testing.T) {
	t.Run("should trim edge whitespace and keep inner spaces", func(t *testing.T) {
		assert.Equal(t, "correct horse", NormalizePassword(" \tcorrect horse\n "))
	})
}

func TestPasswordString(t *testing.T) {
	t.Run("should hide plaintext when printed", func(t *testing.T) {
		password, err := NewPassword("secret-password")
		require.NoError(t, err)

		assert.Equal(t, "[REDACTED]", fmt.Sprint(password))
		assert.NotContains(t, fmt.Sprintf("%v %s", password, password), "secret-password")
	})
}
