package kernel

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewNonEmptyString(t *testing.T) {
	t.Run("should create string from non-empty value", func(t *testing.T) {
		str, err := NewNonEmptyString("mellow")

		require.NoError(t, err)
		assert.Equal(t, "mellow", str.String())
	})

	t.Run("should trim surrounding whitespace", func(t *testing.T) {
		str, err := NewNonEmptyString("  my board\t\n")

		require.NoError(t, err)
		assert.Equal(t, "my board", str.String())
	})

	t.Run("should return error for empty string", func(t *testing.T) {
		str, err := NewNonEmptyString("")

		assert.ErrorIs(t, err, ErrEmptyString)
		assert.Equal(t, NonEmptyString{}, str)
	})

	t.Run("should return error for whitespace-only string", func(t *testing.T) {
		str, err := NewNonEmptyString(" \t\n")

		assert.ErrorIs(t, err, ErrEmptyString)
		assert.Equal(t, NonEmptyString{}, str)
	})
}
