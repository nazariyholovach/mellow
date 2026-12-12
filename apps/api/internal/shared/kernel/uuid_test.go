package kernel

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseUUID(t *testing.T) {
	t.Run("should parse UUID from valid string", func(t *testing.T) {
		val := "550e8400-e29b-41d4-a716-446655440000"

		id, err := ParseUUID(val)

		require.NoError(t, err)
		assert.Equal(t, val, id.String())
	})

	t.Run("should normalize uppercase string to lowercase", func(t *testing.T) {
		id, err := ParseUUID("550E8400-E29B-41D4-A716-446655440000")

		require.NoError(t, err)
		assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", id.String())
	})

	t.Run("should parse equal UUIDs from the same string", func(t *testing.T) {
		val := "550e8400-e29b-41d4-a716-446655440000"

		id1, err := ParseUUID(val)
		require.NoError(t, err)

		id2, err := ParseUUID(val)
		require.NoError(t, err)

		assert.Equal(t, id1, id2)
	})

	t.Run("should return error for malformed string", func(t *testing.T) {
		id, err := ParseUUID("invalid-uuid")

		assert.ErrorIs(t, err, ErrInvalidUUID)
		assert.Equal(t, UUID{}, id)
	})

	t.Run("should return error for empty string", func(t *testing.T) {
		id, err := ParseUUID("")

		assert.ErrorIs(t, err, ErrInvalidUUID)
		assert.Equal(t, UUID{}, id)
	})

	t.Run("should return error for string with invalid characters", func(t *testing.T) {
		id, err := ParseUUID("550e8400-e29b-41d4-a716-44665544zzzz")

		assert.ErrorIs(t, err, ErrInvalidUUID)
		assert.Equal(t, UUID{}, id)
	})
}

func TestGenerateUUID(t *testing.T) {
	t.Run("should generate valid UUID", func(t *testing.T) {
		id := GenerateUUID()

		parsed, err := uuid.Parse(id.String())

		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, parsed)
	})

	t.Run("should generate different UUIDs", func(t *testing.T) {
		assert.NotEqual(t, GenerateUUID(), GenerateUUID())
	})

	t.Run("should generate UUID that round-trips through ParseUUID", func(t *testing.T) {
		id := GenerateUUID()

		parsed, err := ParseUUID(id.String())

		require.NoError(t, err)
		assert.Equal(t, id, parsed)
	})
}

func TestNewUUID(t *testing.T) {
	t.Run("should wrap the given UUID", func(t *testing.T) {
		val := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

		id := NewUUID(val)

		assert.Equal(t, val.String(), id.String())
	})
}
