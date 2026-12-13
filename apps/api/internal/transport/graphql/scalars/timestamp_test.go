package scalars

import (
	"bytes"
	"testing"
	"time"

	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMarshalTimestamp(t *testing.T) {
	t.Run("should write timestamp as quoted RFC 3339 string", func(t *testing.T) {
		timestamp := kernel.NewTimestamp(time.Date(2026, 12, 14, 10, 30, 0, 0, time.UTC))

		var buf bytes.Buffer
		MarshalTimestamp(timestamp).MarshalGQL(&buf)

		assert.Equal(t, `"2026-12-14T10:30:00.000Z"`, buf.String())
	})
}

func TestUnmarshalTimestamp(t *testing.T) {
	t.Run("should parse valid timestamp", func(t *testing.T) {
		timestamp, err := UnmarshalTimestamp("2026-12-14T10:30:00Z")

		require.NoError(t, err)
		assert.Equal(t, time.Date(2026, 12, 14, 10, 30, 0, 0, time.UTC), timestamp.Time())
	})

	t.Run("should reject non-string value", func(t *testing.T) {
		timestamp, err := UnmarshalTimestamp(42)

		assert.EqualError(t, err, "timestamp must be a string")
		assert.Equal(t, kernel.Timestamp{}, timestamp)
	})

	t.Run("should reject invalid timestamp", func(t *testing.T) {
		timestamp, err := UnmarshalTimestamp("14.12.2026")

		assert.ErrorIs(t, err, kernel.ErrInvalidTimestamp)
		assert.Equal(t, kernel.Timestamp{}, timestamp)
	})
}
