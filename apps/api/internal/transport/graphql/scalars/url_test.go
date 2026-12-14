package scalars

import (
	"bytes"
	"testing"

	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMarshalURL(t *testing.T) {
	t.Run("should write url as quoted string", func(t *testing.T) {
		url, err := kernel.NewURL("https://example.com/board")
		require.NoError(t, err)

		var buf bytes.Buffer
		MarshalURL(url).MarshalGQL(&buf)

		assert.Equal(t, `"https://example.com/board"`, buf.String())
	})
}

func TestUnmarshalURL(t *testing.T) {
	t.Run("should parse valid url", func(t *testing.T) {
		url, err := UnmarshalURL("https://example.com/board")

		require.NoError(t, err)
		assert.Equal(t, "https://example.com/board", url.String())
	})

	t.Run("should reject non-string value", func(t *testing.T) {
		url, err := UnmarshalURL(42)

		assert.EqualError(t, err, "url must be a string")
		assert.Equal(t, kernel.URL{}, url)
	})

	t.Run("should reject invalid url", func(t *testing.T) {
		url, err := UnmarshalURL("not a url")

		assert.ErrorIs(t, err, kernel.ErrInvalidURL)
		assert.Equal(t, kernel.URL{}, url)
	})
}
