package kernel

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewNonNegativeInt(t *testing.T) {
	t.Run("should create integer from zero", func(t *testing.T) {
		number, err := NewNonNegativeInt(0)

		require.NoError(t, err)
		assert.Equal(t, 0, number.Int())
	})

	t.Run("should create integer from positive value", func(t *testing.T) {
		number, err := NewNonNegativeInt(42)

		require.NoError(t, err)
		assert.Equal(t, 42, number.Int())
	})

	t.Run("should create integer from the largest value", func(t *testing.T) {
		number, err := NewNonNegativeInt(math.MaxInt)

		require.NoError(t, err)
		assert.Equal(t, math.MaxInt, number.Int())
	})

	t.Run("should return error for negative value", func(t *testing.T) {
		number, err := NewNonNegativeInt(-1)

		assert.ErrorIs(t, err, ErrInvalidNonNegativeInt)
		assert.Equal(t, NonNegativeInt{}, number)
	})
}
