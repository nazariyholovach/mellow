package kernel

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTimestamp(t *testing.T) {
	t.Run("should create timestamp from valid ISO string", func(t *testing.T) {
		val := "2026-12-10T12:30:00Z"

		timestamp, err := NewTimestamp(val)

		require.NoError(t, err)
		assert.Equal(t, val, timestamp.String())
	})

	t.Run("should keep fractional seconds", func(t *testing.T) {
		val := "2026-12-10T12:30:00.123456Z"

		timestamp, err := NewTimestamp(val)

		require.NoError(t, err)
		assert.Equal(t, val, timestamp.String())
	})

	t.Run("should convert time zone offset to UTC", func(t *testing.T) {
		timestamp, err := NewTimestamp("2026-12-10T14:30:00+02:00")

		require.NoError(t, err)
		assert.Equal(t, "2026-12-10T12:30:00Z", timestamp.String())
	})

	t.Run("should create equal timestamps for the same instant in different zones", func(t *testing.T) {
		timestamp1, err := NewTimestamp("2026-12-10T12:30:00Z")
		require.NoError(t, err)

		timestamp2, err := NewTimestamp("2026-12-10T14:30:00+02:00")
		require.NoError(t, err)

		assert.Equal(t, timestamp1, timestamp2)
	})

	t.Run("should return error for invalid timestamps", func(t *testing.T) {
		invalidTimestamps := map[string]string{
			"empty string":      "",
			"malformed string":  "invalid-timestamp",
			"date only":         "2026-12-10",
			"missing time zone": "2026-12-10T12:30:00",
			"space separator":   "2026-12-10 12:30:00Z",
			"impossible date":   "2026-02-30T12:30:00Z",
		}

		for name, val := range invalidTimestamps {
			t.Run(name, func(t *testing.T) {
				timestamp, err := NewTimestamp(val)

				assert.ErrorIs(t, err, ErrInvalidTimestamp)
				assert.Equal(t, Timestamp{}, timestamp)
			})
		}
	})
}
