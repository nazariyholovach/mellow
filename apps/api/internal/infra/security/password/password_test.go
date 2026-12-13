package password

import (
	"strings"
	"testing"

	"github.com/alexedwards/argon2id"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHash(t *testing.T) {
	hasher := NewHasher()

	t.Run("should return argon2id hash that differs from raw password", func(t *testing.T) {
		hashed, err := hasher.Hash("correct-horse-battery-staple")

		require.NoError(t, err)
		assert.True(t, strings.HasPrefix(hashed, "$argon2id$"))
		assert.NotContains(t, hashed, "correct-horse-battery-staple")
	})

	t.Run("should produce different hashes for same password", func(t *testing.T) {
		first, err := hasher.Hash("correct-horse-battery-staple")
		require.NoError(t, err)

		second, err := hasher.Hash("correct-horse-battery-staple")
		require.NoError(t, err)

		assert.NotEqual(t, first, second)
	})

	t.Run("should encode OWASP minimum parameters", func(t *testing.T) {
		hashed, err := hasher.Hash("correct-horse-battery-staple")

		require.NoError(t, err)
		assert.Contains(t, hashed, "$m=19456,t=2,p=1$")
	})
}

func TestCompare(t *testing.T) {
	hasher := NewHasher()

	hashed, err := hasher.Hash("correct-horse-battery-staple")
	require.NoError(t, err)

	t.Run("should accept matching password", func(t *testing.T) {
		assert.NoError(t, hasher.Compare("correct-horse-battery-staple", hashed))
	})

	t.Run("should reject wrong password", func(t *testing.T) {
		assert.ErrorIs(t, hasher.Compare("wrong-password", hashed), ErrMismatch)
	})

	t.Run("should be case sensitive", func(t *testing.T) {
		assert.ErrorIs(t, hasher.Compare("Correct-Horse-Battery-Staple", hashed), ErrMismatch)
	})

	t.Run("should accept hash created with earlier parameters", func(t *testing.T) {
		earlier, err := argon2id.CreateHash("correct-horse-battery-staple", argon2id.DefaultParams)
		require.NoError(t, err)

		assert.NoError(t, hasher.Compare("correct-horse-battery-staple", earlier))
	})

	t.Run("should reject empty password", func(t *testing.T) {
		assert.ErrorIs(t, hasher.Compare("", hashed), ErrMismatch)
	})

	t.Run("should return invalid hash error for malformed hash", func(t *testing.T) {
		malformed := []string{
			"",
			"not-a-hash",
			"$2a$10$abcdefghijklmnopqrstuuJ8bX9E0P7p6sFZQ1R1c0M8v2D0xYq",
			strings.Replace(hashed, "$argon2id$", "$argon2i$", 1),
		}

		for _, hash := range malformed {
			assert.ErrorIs(t, hasher.Compare("correct-horse-battery-staple", hash), ErrInvalidHash, hash)
		}
	})
}
