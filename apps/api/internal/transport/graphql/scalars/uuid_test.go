package scalars

import (
	"bytes"
	"testing"

	"github.com/google/uuid"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMarshalUUID(t *testing.T) {
	t.Run("should write uuid as quoted string", func(t *testing.T) {
		id := kernel.NewUUID(uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"))

		var buf bytes.Buffer
		MarshalUUID(id).MarshalGQL(&buf)

		assert.Equal(t, `"550e8400-e29b-41d4-a716-446655440000"`, buf.String())
	})
}

func TestUnmarshalUUID(t *testing.T) {
	t.Run("should parse valid uuid", func(t *testing.T) {
		id, err := UnmarshalUUID("550e8400-e29b-41d4-a716-446655440000")

		require.NoError(t, err)
		assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", id.String())
	})

	t.Run("should reject non-string value", func(t *testing.T) {
		id, err := UnmarshalUUID(42)

		assert.EqualError(t, err, "uuid must be a string")
		assert.Equal(t, kernel.UUID{}, id)
	})

	t.Run("should reject invalid uuid", func(t *testing.T) {
		id, err := UnmarshalUUID("not-a-uuid")

		assert.ErrorIs(t, err, kernel.ErrInvalidUUID)
		assert.Equal(t, kernel.UUID{}, id)
	})
}
