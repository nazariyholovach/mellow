package token

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRefreshIssuerGenerate(t *testing.T) {
	t.Run("should generate 32 random bytes encoded as hex", func(t *testing.T) {
		issuer := NewRefreshIssuer()

		token := issuer.Generate()

		assert.Len(t, token, 64)

		decoded, err := hex.DecodeString(token)
		require.NoError(t, err)
		assert.Len(t, decoded, 32)
	})

	t.Run("should generate different tokens on each call", func(t *testing.T) {
		issuer := NewRefreshIssuer()

		token1 := issuer.Generate()
		token2 := issuer.Generate()

		assert.NotEqual(t, token1, token2)
	})
}

func TestRefreshIssuerHash(t *testing.T) {
	t.Run("should be deterministic", func(t *testing.T) {
		issuer := NewRefreshIssuer()

		assert.Equal(t, issuer.Hash("token"), issuer.Hash("token"))
	})

	t.Run("should differ from the raw token", func(t *testing.T) {
		issuer := NewRefreshIssuer()

		assert.NotEqual(t, "token", issuer.Hash("token"))
	})

	t.Run("should produce different hashes for different tokens", func(t *testing.T) {
		issuer := NewRefreshIssuer()

		assert.NotEqual(t, issuer.Hash("token-a"), issuer.Hash("token-b"))
	})

	t.Run("should produce a sha256 hex digest", func(t *testing.T) {
		issuer := NewRefreshIssuer()

		assert.Equal(
			t,
			"3c469e9d6c5875d37a43f353d4f88e61fcf812c66eee3457465a40b0da4153e0",
			issuer.Hash("token"),
		)
	})
}
