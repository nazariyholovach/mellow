package kernel

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPositiveInt(t *testing.T) {
	t.Run("should create integer from one", func(t *testing.T) {
		number, err := NewPositiveInt(1)

		require.NoError(t, err)
		assert.Equal(t, 1, number.Int())
	})

	t.Run("should create integer from the largest value", func(t *testing.T) {
		number, err := NewPositiveInt(math.MaxInt)

		require.NoError(t, err)
		assert.Equal(t, math.MaxInt, number.Int())
	})

	t.Run("should return error for zero", func(t *testing.T) {
		number, err := NewPositiveInt(0)

		assert.ErrorIs(t, err, ErrInvalidPositiveInt)
		assert.Equal(t, PositiveInt{}, number)
	})

	t.Run("should return error for negative value", func(t *testing.T) {
		number, err := NewPositiveInt(-1)

		assert.ErrorIs(t, err, ErrInvalidPositiveInt)
		assert.Equal(t, PositiveInt{}, number)
	})
}
