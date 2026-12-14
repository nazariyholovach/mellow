package kernel

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTimestamp(t *testing.T) {
	t.Run("should parse timestamp from valid ISO string", func(t *testing.T) {
		timestamp, err := ParseTimestamp("2026-12-10T12:30:00Z")

		require.NoError(t, err)
		assert.Equal(t, "2026-12-10T12:30:00.000Z", timestamp.String())
	})

	t.Run("should format fractional seconds as milliseconds", func(t *testing.T) {
		timestamp, err := ParseTimestamp("2026-12-10T12:30:00.123456Z")

		require.NoError(t, err)
		assert.Equal(t, "2026-12-10T12:30:00.123Z", timestamp.String())
	})

	t.Run("should convert time zone offset to UTC", func(t *testing.T) {
		timestamp, err := ParseTimestamp("2026-12-10T14:30:00+02:00")

		require.NoError(t, err)
		assert.Equal(t, "2026-12-10T12:30:00.000Z", timestamp.String())
	})

	t.Run("should parse equal timestamps for the same instant in different zones", func(t *testing.T) {
		timestamp1, err := ParseTimestamp("2026-12-10T12:30:00Z")
		require.NoError(t, err)

		timestamp2, err := ParseTimestamp("2026-12-10T14:30:00+02:00")
		require.NoError(t, err)

		assert.Equal(t, timestamp1, timestamp2)
	})

	t.Run("should accept time zone offsets within range", func(t *testing.T) {
		validOffsets := map[string]struct {
			val  string
			want string
		}{
			"zulu":                    {"2026-12-10T12:30:00Z", "2026-12-10T12:30:00.000Z"},
			"zero offset":             {"2026-12-10T12:30:00+00:00", "2026-12-10T12:30:00.000Z"},
			"largest positive offset": {"2026-12-10T12:30:00+23:59", "2026-12-09T12:31:00.000Z"},
			"largest negative offset": {"2026-12-10T12:30:00-23:59", "2026-12-11T12:29:00.000Z"},
		}

		for name, tc := range validOffsets {
			t.Run(name, func(t *testing.T) {
				timestamp, err := ParseTimestamp(tc.val)

				require.NoError(t, err)
				assert.Equal(t, tc.want, timestamp.String())
			})
		}
	})

	t.Run("should accept timestamps whose UTC year stays in range", func(t *testing.T) {
		boundaryTimestamps := map[string]struct {
			val  string
			want string
		}{
			"upper bound": {"9999-12-31T22:59:59-01:00", "9999-12-31T23:59:59.000Z"},
			"lower bound": {"0000-01-01T01:00:00+01:00", "0000-01-01T00:00:00.000Z"},
		}

		for name, tc := range boundaryTimestamps {
			t.Run(name, func(t *testing.T) {
				timestamp, err := ParseTimestamp(tc.val)

				require.NoError(t, err)
				assert.Equal(t, tc.want, timestamp.String())
			})
		}
	})

	t.Run("should return error for invalid timestamps", func(t *testing.T) {
		invalidTimestamps := map[string]string{
			"empty string":      "",
			"malformed string":  "invalid-timestamp",
			"date only":         "2026-12-10",
			"missing time zone": "2026-12-10T12:30:00",
			"space separator":   "2026-12-10 12:30:00Z",
			"impossible date":   "2026-02-30T12:30:00Z",

			"positive offset hours above 23":   "2026-12-10T12:30:00+24:00",
			"negative offset hours above 23":   "2026-12-10T12:30:00-24:00",
			"positive offset minutes above 59": "2026-12-10T12:30:00+00:60",
			"negative offset minutes above 59": "2026-12-10T12:30:00-00:60",
			"offset far out of range":          "2026-12-10T12:30:00+99:99",

			"UTC year above 9999": "9999-12-31T23:59:59-01:00",
			"UTC year below 0":    "0000-01-01T00:00:00+01:00",
		}

		for name, val := range invalidTimestamps {
			t.Run(name, func(t *testing.T) {
				timestamp, err := ParseTimestamp(val)

				assert.ErrorIs(t, err, ErrInvalidTimestamp)
				assert.Equal(t, Timestamp{}, timestamp)
			})
		}
	})
}

func TestNewTimestamp(t *testing.T) {
	t.Run("should convert the given time to UTC", func(t *testing.T) {
		val := time.Date(2026, 12, 10, 14, 30, 0, 0, time.FixedZone("UTC+2", 2*60*60))

		timestamp := NewTimestamp(val)

		assert.Equal(t, time.UTC, timestamp.Time().Location())
		assert.True(t, val.Equal(timestamp.Time()))
	})
}
