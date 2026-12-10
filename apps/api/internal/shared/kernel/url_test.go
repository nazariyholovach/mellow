package kernel

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewURL(t *testing.T) {
	t.Run("should create URL from https string", func(t *testing.T) {
		val := "https://example.com/boards/1?tab=shared#top"

		u, err := NewURL(val)

		require.NoError(t, err)
		assert.Equal(t, val, u.String())
	})

	t.Run("should create URL from http string with port", func(t *testing.T) {
		val := "http://localhost:8080/health"

		u, err := NewURL(val)

		require.NoError(t, err)
		assert.Equal(t, val, u.String())
	})

	t.Run("should trim surrounding whitespace", func(t *testing.T) {
		u, err := NewURL("  https://example.com\n")

		require.NoError(t, err)
		assert.Equal(t, "https://example.com", u.String())
	})

	t.Run("should return error for invalid URLs", func(t *testing.T) {
		invalidURLs := map[string]string{
			"empty string":       "",
			"missing scheme":     "example.com/boards",
			"unsupported scheme": "ftp://example.com",
			"script scheme":      "javascript:alert(1)",
			"missing host":       "https://",
			"port without host":  "https://:8080",
			"relative path":      "/boards/1",
			"malformed escape":   "https://example.com/%zz",
		}

		for name, val := range invalidURLs {
			t.Run(name, func(t *testing.T) {
				u, err := NewURL(val)

				assert.ErrorIs(t, err, ErrInvalidURL)
				assert.Equal(t, URL{}, u)
			})
		}
	})
}
