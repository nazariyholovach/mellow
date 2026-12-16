package token

import (
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewVerificationCodeIssuer(t *testing.T) {
	t.Run("should initialize issuer with config", func(t *testing.T) {
		cfg := VerificationCodeConfig{
			Secret: "test-secret-that-is-at-least-32-bytes",
			TTL:    15 * time.Minute,
		}

		issuer, err := NewVerificationCodeIssuer(cfg)

		require.NoError(t, err)
		require.NotNil(t, issuer)
		assert.Equal(t, cfg.Secret, issuer.secret)
		assert.Equal(t, cfg.TTL, issuer.ttl)
	})

	t.Run("should accept secret of exactly 32 bytes", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(VerificationCodeConfig{
			Secret: "12345678901234567890123456789012",
			TTL:    15 * time.Minute,
		})

		require.NoError(t, err)
		assert.NotNil(t, issuer)
	})

	t.Run("should return error for short secret", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(VerificationCodeConfig{
			Secret: "1234567890123456789012345678901",
			TTL:    15 * time.Minute,
		})

		assert.ErrorIs(t, err, ErrSecretTooShort)
		assert.Nil(t, issuer)
	})

	t.Run("should return error for empty secret", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(VerificationCodeConfig{
			Secret: "",
			TTL:    15 * time.Minute,
		})

		assert.ErrorIs(t, err, ErrSecretTooShort)
		assert.Nil(t, issuer)
	})

	t.Run("should return error for zero ttl", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(VerificationCodeConfig{
			Secret: "test-secret-that-is-at-least-32-bytes",
			TTL:    0,
		})

		assert.ErrorIs(t, err, ErrInvalidTTL)
		assert.Nil(t, issuer)
	})

	t.Run("should return error for negative ttl", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(VerificationCodeConfig{
			Secret: "test-secret-that-is-at-least-32-bytes",
			TTL:    -time.Minute,
		})

		assert.ErrorIs(t, err, ErrInvalidTTL)
		assert.Nil(t, issuer)
	})

	t.Run("should return error for subsecond ttl", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(VerificationCodeConfig{
			Secret: "test-secret-that-is-at-least-32-bytes",
			TTL:    500 * time.Millisecond,
		})

		assert.ErrorIs(t, err, ErrInvalidTTL)
		assert.Nil(t, issuer)
	})
}

func TestVerificationCodeIssuerGenerate(t *testing.T) {
	cfg := VerificationCodeConfig{
		Secret: "test-secret-that-is-at-least-32-bytes",
		TTL:    15 * time.Minute,
	}

	t.Run("should generate six digit codes padded with zeros", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(cfg)
		require.NoError(t, err)
		sixDigits := regexp.MustCompile(`^[0-9]{6}$`)

		for range 1000 {
			code := issuer.Generate()

			assert.Regexp(t, sixDigits, code.Value)
		}
	})

	t.Run("should generate different codes across calls", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(cfg)
		require.NoError(t, err)
		seen := map[string]struct{}{}

		for range 20 {
			seen[issuer.Generate().Value] = struct{}{}
		}

		assert.Greater(t, len(seen), 1)
	})

	t.Run("should expire after ttl", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(cfg)
		require.NoError(t, err)
		before := time.Now()

		code := issuer.Generate()

		assert.WithinDuration(t, before.Add(cfg.TTL), code.ExpiresAt.Time(), time.Second)
	})

	t.Run("should return expiry in UTC", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(cfg)
		require.NoError(t, err)

		code := issuer.Generate()

		assert.Equal(t, time.UTC, code.ExpiresAt.Time().Location())
	})
}

func TestVerificationCodeIssuerHash(t *testing.T) {
	cfg := VerificationCodeConfig{
		Secret: "test-secret-that-is-at-least-32-bytes",
		TTL:    15 * time.Minute,
	}

	t.Run("should be deterministic", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(cfg)
		require.NoError(t, err)

		assert.Equal(t, issuer.Hash("123456"), issuer.Hash("123456"))
	})

	t.Run("should differ from the raw code", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(cfg)
		require.NoError(t, err)

		assert.NotEqual(t, "123456", issuer.Hash("123456"))
	})

	t.Run("should produce different hashes for different codes", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(cfg)
		require.NoError(t, err)

		assert.NotEqual(t, issuer.Hash("123456"), issuer.Hash("654321"))
	})

	t.Run("should produce different hashes for different secrets", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(cfg)
		require.NoError(t, err)
		otherIssuer, err := NewVerificationCodeIssuer(VerificationCodeConfig{
			Secret: "another-secret-that-is-at-least-32-bytes",
			TTL:    cfg.TTL,
		})
		require.NoError(t, err)

		assert.NotEqual(t, issuer.Hash("123456"), otherIssuer.Hash("123456"))
	})

	t.Run("should produce an hmac-sha256 hex digest", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(cfg)
		require.NoError(t, err)

		assert.Equal(
			t,
			"0219f24e683f06e74172db97ee6c761f20325bb905380165de5f4e0dcbcd474d",
			issuer.Hash("123456"),
		)
	})
}

func TestVerificationCodeIssuerCompare(t *testing.T) {
	cfg := VerificationCodeConfig{
		Secret: "test-secret-that-is-at-least-32-bytes",
		TTL:    15 * time.Minute,
	}

	t.Run("should match code with its hash", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(cfg)
		require.NoError(t, err)

		assert.True(t, issuer.Compare("123456", issuer.Hash("123456")))
	})

	t.Run("should not match different code", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(cfg)
		require.NoError(t, err)

		assert.False(t, issuer.Compare("654321", issuer.Hash("123456")))
	})

	t.Run("should not match hash made with different secret", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(cfg)
		require.NoError(t, err)
		otherIssuer, err := NewVerificationCodeIssuer(VerificationCodeConfig{
			Secret: "another-secret-that-is-at-least-32-bytes",
			TTL:    cfg.TTL,
		})
		require.NoError(t, err)

		assert.False(t, issuer.Compare("123456", otherIssuer.Hash("123456")))
	})

	t.Run("should not match raw code used as hash", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(cfg)
		require.NoError(t, err)

		assert.False(t, issuer.Compare("123456", "123456"))
	})

	t.Run("should not match empty hash", func(t *testing.T) {
		issuer, err := NewVerificationCodeIssuer(cfg)
		require.NoError(t, err)

		assert.False(t, issuer.Compare("123456", ""))
	})
}
