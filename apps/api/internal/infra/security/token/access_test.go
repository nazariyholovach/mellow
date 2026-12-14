package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validAccessConfig() AccessConfig {
	return AccessConfig{
		Secret: []byte("test-secret-that-is-at-least-32-bytes"),
		TTL:    15 * time.Minute,
	}
}

func newTestAccessIssuer(t *testing.T) *AccessIssuer {
	t.Helper()

	issuer, err := NewAccessIssuer(validAccessConfig())
	require.NoError(t, err)

	return issuer
}

func TestNewAccessIssuer(t *testing.T) {
	t.Run("should initialize issuer with config", func(t *testing.T) {
		cfg := validAccessConfig()

		issuer, err := NewAccessIssuer(cfg)

		require.NoError(t, err)
		require.NotNil(t, issuer)
		assert.Equal(t, cfg.Secret, issuer.secret)
		assert.Equal(t, cfg.TTL, issuer.ttl)
	})

	t.Run("should accept secret of exactly 32 bytes", func(t *testing.T) {
		cfg := validAccessConfig()
		cfg.Secret = []byte("12345678901234567890123456789012")

		issuer, err := NewAccessIssuer(cfg)

		require.NoError(t, err)
		assert.NotNil(t, issuer)
	})

	t.Run("should return error for short secret", func(t *testing.T) {
		cfg := validAccessConfig()
		cfg.Secret = []byte("1234567890123456789012345678901")

		issuer, err := NewAccessIssuer(cfg)

		assert.ErrorIs(t, err, ErrSecretTooShort)
		assert.Nil(t, issuer)
	})

	t.Run("should return error for empty secret", func(t *testing.T) {
		cfg := validAccessConfig()
		cfg.Secret = nil

		issuer, err := NewAccessIssuer(cfg)

		assert.ErrorIs(t, err, ErrSecretTooShort)
		assert.Nil(t, issuer)
	})

	t.Run("should return error for zero ttl", func(t *testing.T) {
		cfg := validAccessConfig()
		cfg.TTL = 0

		issuer, err := NewAccessIssuer(cfg)

		assert.ErrorIs(t, err, ErrInvalidTTL)
		assert.Nil(t, issuer)
	})

	t.Run("should return error for negative ttl", func(t *testing.T) {
		cfg := validAccessConfig()
		cfg.TTL = -time.Minute

		issuer, err := NewAccessIssuer(cfg)

		assert.ErrorIs(t, err, ErrInvalidTTL)
		assert.Nil(t, issuer)
	})

	t.Run("should return error for subsecond ttl", func(t *testing.T) {
		cfg := validAccessConfig()
		cfg.TTL = 500 * time.Millisecond

		issuer, err := NewAccessIssuer(cfg)

		assert.ErrorIs(t, err, ErrInvalidTTL)
		assert.Nil(t, issuer)
	})
}

func TestGenerate(t *testing.T) {
	t.Run("should generate valid token", func(t *testing.T) {
		issuer := newTestAccessIssuer(t)
		userID := kernel.NewUUID(uuid.New())

		token, err := issuer.Generate(userID)

		require.NoError(t, err)
		require.NotEmpty(t, token.Value)

		parsedID, err := issuer.Parse(token.Value)

		require.NoError(t, err)
		assert.Equal(t, userID, parsedID)
	})

	t.Run("should generate different tokens for different users", func(t *testing.T) {
		issuer := newTestAccessIssuer(t)

		token1, err := issuer.Generate(kernel.NewUUID(uuid.New()))
		require.NoError(t, err)

		token2, err := issuer.Generate(kernel.NewUUID(uuid.New()))
		require.NoError(t, err)

		assert.NotEqual(t, token1.Value, token2.Value)
	})

	t.Run("should generate token with correct claims", func(t *testing.T) {
		issuer := newTestAccessIssuer(t)
		userID := kernel.NewUUID(uuid.New())
		before := time.Now()

		issued, err := issuer.Generate(userID)
		require.NoError(t, err)

		claims := &jwt.RegisteredClaims{}
		token, err := jwt.ParseWithClaims(
			issued.Value,
			claims,
			func(token *jwt.Token) (any, error) {
				return validAccessConfig().Secret, nil
			},
		)

		require.NoError(t, err)
		require.True(t, token.Valid)
		assert.Equal(t, jwt.SigningMethodHS256, token.Method)
		assert.Equal(t, userID.String(), claims.Subject)
		assert.WithinDuration(t, before, claims.IssuedAt.Time, time.Second)
		assert.WithinDuration(t, before.Add(validAccessConfig().TTL), claims.ExpiresAt.Time, time.Second)
	})

	t.Run("should return the expiry signed into the token", func(t *testing.T) {
		issuer := newTestAccessIssuer(t)

		issued, err := issuer.Generate(kernel.NewUUID(uuid.New()))
		require.NoError(t, err)

		claims := &jwt.RegisteredClaims{}
		_, err = jwt.ParseWithClaims(issued.Value, claims, func(token *jwt.Token) (any, error) {
			return validAccessConfig().Secret, nil
		})
		require.NoError(t, err)

		assert.True(t, claims.ExpiresAt.Equal(issued.ExpiresAt.Time()))
	})

	t.Run("should return expiry in UTC", func(t *testing.T) {
		issuer := newTestAccessIssuer(t)

		issued, err := issuer.Generate(kernel.NewUUID(uuid.New()))
		require.NoError(t, err)

		assert.Equal(t, time.UTC, issued.ExpiresAt.Time().Location())
	})
}

func TestParse(t *testing.T) {
	t.Run("should parse valid token", func(t *testing.T) {
		issuer := newTestAccessIssuer(t)
		userID := kernel.NewUUID(uuid.New())

		token, err := issuer.Generate(userID)
		require.NoError(t, err)

		parsedID, err := issuer.Parse(token.Value)

		require.NoError(t, err)
		assert.Equal(t, userID, parsedID)
	})

	t.Run("should return error for invalid token", func(t *testing.T) {
		issuer := newTestAccessIssuer(t)

		userID, err := issuer.Parse("invalid-token")

		assert.ErrorIs(t, err, ErrInvalidAccessToken)
		assert.Equal(t, kernel.UUID{}, userID)
	})

	t.Run("should return error for empty token", func(t *testing.T) {
		issuer := newTestAccessIssuer(t)

		userID, err := issuer.Parse("")

		assert.ErrorIs(t, err, ErrInvalidAccessToken)
		assert.Equal(t, kernel.UUID{}, userID)
	})

	t.Run("should return error for expired token", func(t *testing.T) {
		issuer := newTestAccessIssuer(t)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
			Subject:   uuid.NewString(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
		}).SignedString(validAccessConfig().Secret)
		require.NoError(t, err)

		userID, err := issuer.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidAccessToken)
		assert.Equal(t, kernel.UUID{}, userID)
	})

	t.Run("should return error for token signed with another secret", func(t *testing.T) {
		issuer := newTestAccessIssuer(t)
		cfg := validAccessConfig()
		cfg.Secret = []byte("another-secret-that-is-at-least-32-bytes")
		otherIssuer, err := NewAccessIssuer(cfg)
		require.NoError(t, err)

		token, err := issuer.Generate(kernel.NewUUID(uuid.New()))
		require.NoError(t, err)

		userID, err := otherIssuer.Parse(token.Value)

		assert.ErrorIs(t, err, ErrInvalidAccessToken)
		assert.Equal(t, kernel.UUID{}, userID)
	})

	t.Run("should return error for token signed with unsupported algorithm", func(t *testing.T) {
		issuer := newTestAccessIssuer(t)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS384, jwt.RegisteredClaims{
			Subject:   uuid.NewString(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		}).SignedString(validAccessConfig().Secret)
		require.NoError(t, err)

		userID, err := issuer.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidAccessToken)
		assert.Equal(t, kernel.UUID{}, userID)
	})

	t.Run("should return error for token without expiration", func(t *testing.T) {
		issuer := newTestAccessIssuer(t)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
			Subject: uuid.NewString(),
		}).SignedString(validAccessConfig().Secret)
		require.NoError(t, err)

		userID, err := issuer.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidAccessToken)
		assert.Equal(t, kernel.UUID{}, userID)
	})

	t.Run("should return error for invalid UUID in subject", func(t *testing.T) {
		issuer := newTestAccessIssuer(t)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
			Subject:   "invalid-uuid",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		}).SignedString(validAccessConfig().Secret)
		require.NoError(t, err)

		userID, err := issuer.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidAccessToken)
		assert.Equal(t, kernel.UUID{}, userID)
	})
}
