package scalars

import (
	"bytes"
	"testing"

	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMarshalEmail(t *testing.T) {
	t.Run("should write email as quoted string", func(t *testing.T) {
		email, err := kernel.NewEmail("user@example.com")
		require.NoError(t, err)

		var buf bytes.Buffer
		MarshalEmail(email).MarshalGQL(&buf)

		assert.Equal(t, `"user@example.com"`, buf.String())
	})
}

func TestUnmarshalEmail(t *testing.T) {
	t.Run("should parse valid email", func(t *testing.T) {
		email, err := UnmarshalEmail("User@Example.com")

		require.NoError(t, err)
		assert.Equal(t, "user@example.com", email.String())
	})

	t.Run("should reject non-string value", func(t *testing.T) {
		email, err := UnmarshalEmail(42)

		assert.EqualError(t, err, "email must be a string")
		assert.Equal(t, kernel.Email{}, email)
	})

	t.Run("should reject invalid email", func(t *testing.T) {
		email, err := UnmarshalEmail("not-an-email")

		assert.ErrorIs(t, err, kernel.ErrInvalidEmail)
		assert.Equal(t, kernel.Email{}, email)
	})
}
