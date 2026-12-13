package token

import (
	"encoding/hex"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validRefreshConfig() RefreshConfig {
	return RefreshConfig{
		TTL: 168 * time.Hour,
	}
}

func newTestRefreshIssuer(t *testing.T) *RefreshIssuer {
	t.Helper()

	issuer, err := NewRefreshIssuer(validRefreshConfig())
	require.NoError(t, err)

	return issuer
}

func TestNewRefreshIssuer(t *testing.T) {
	t.Run("should initialize issuer with config", func(t *testing.T) {
		cfg := validRefreshConfig()

		issuer, err := NewRefreshIssuer(cfg)

		require.NoError(t, err)
		require.NotNil(t, issuer)
		assert.Equal(t, cfg.TTL, issuer.ttl)
	})

	t.Run("should return error for zero ttl", func(t *testing.T) {
		cfg := validRefreshConfig()
		cfg.TTL = 0

		issuer, err := NewRefreshIssuer(cfg)

		assert.ErrorIs(t, err, ErrInvalidTTL)
		assert.Nil(t, issuer)
	})

	t.Run("should return error for negative ttl", func(t *testing.T) {
		cfg := validRefreshConfig()
		cfg.TTL = -time.Minute

		issuer, err := NewRefreshIssuer(cfg)

		assert.ErrorIs(t, err, ErrInvalidTTL)
		assert.Nil(t, issuer)
	})

	t.Run("should return error for subsecond ttl", func(t *testing.T) {
		cfg := validRefreshConfig()
		cfg.TTL = 500 * time.Millisecond

		issuer, err := NewRefreshIssuer(cfg)

		assert.ErrorIs(t, err, ErrInvalidTTL)
		assert.Nil(t, issuer)
	})
}

func TestRefreshIssuerGenerate(t *testing.T) {
	t.Run("should generate 32 random bytes encoded as hex", func(t *testing.T) {
		issuer := newTestRefreshIssuer(t)

		token := issuer.Generate()

		assert.Len(t, token, 64)

		decoded, err := hex.DecodeString(token)
		require.NoError(t, err)
		assert.Len(t, decoded, 32)
	})

	t.Run("should generate different tokens on each call", func(t *testing.T) {
		issuer := newTestRefreshIssuer(t)

		token1 := issuer.Generate()
		token2 := issuer.Generate()

		assert.NotEqual(t, token1, token2)
	})
}

func TestRefreshIssuerHash(t *testing.T) {
	t.Run("should be deterministic", func(t *testing.T) {
		issuer := newTestRefreshIssuer(t)

		assert.Equal(t, issuer.Hash("token"), issuer.Hash("token"))
	})

	t.Run("should differ from the raw token", func(t *testing.T) {
		issuer := newTestRefreshIssuer(t)

		assert.NotEqual(t, "token", issuer.Hash("token"))
	})

	t.Run("should produce different hashes for different tokens", func(t *testing.T) {
		issuer := newTestRefreshIssuer(t)

		assert.NotEqual(t, issuer.Hash("token-a"), issuer.Hash("token-b"))
	})

	t.Run("should produce a sha256 hex digest", func(t *testing.T) {
		issuer := newTestRefreshIssuer(t)

		assert.Equal(
			t,
			"3c469e9d6c5875d37a43f353d4f88e61fcf812c66eee3457465a40b0da4153e0",
			issuer.Hash("token"),
		)
	})
}

func TestRefreshIssuerExpiresAt(t *testing.T) {
	t.Run("should return now plus ttl", func(t *testing.T) {
		issuer := newTestRefreshIssuer(t)
		before := time.Now()

		expiresAt := issuer.ExpiresAt()

		assert.WithinDuration(t, before.Add(validRefreshConfig().TTL), expiresAt.Time(), time.Second)
	})

	t.Run("should return time in UTC", func(t *testing.T) {
		issuer := newTestRefreshIssuer(t)

		expiresAt := issuer.ExpiresAt()

		assert.Equal(t, time.UTC, expiresAt.Time().Location())
	})
}
