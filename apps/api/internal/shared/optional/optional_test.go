package optional

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMap(t *testing.T) {
	t.Run("should return nil for nil value", func(t *testing.T) {
		result := Map(nil, strconv.Itoa)

		assert.Nil(t, result)
	})

	t.Run("should convert present value", func(t *testing.T) {
		value := 42

		result := Map(&value, strconv.Itoa)

		require.NotNil(t, result)
		assert.Equal(t, "42", *result)
	})
}
