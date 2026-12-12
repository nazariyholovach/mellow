package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validConfig() Config {
	return Config{
		Secret: []byte("test-secret-that-is-at-least-32-bytes"),
		TTL:    15 * time.Minute,
	}
}

func newTestService(t *testing.T) *Service {
	t.Helper()

	service, err := New(validConfig())
	require.NoError(t, err)

	return service
}

func TestNew(t *testing.T) {
	t.Run("should initialize service with config", func(t *testing.T) {
		cfg := validConfig()

		service, err := New(cfg)

		require.NoError(t, err)
		require.NotNil(t, service)
		assert.Equal(t, cfg.Secret, service.secret)
		assert.Equal(t, cfg.TTL, service.ttl)
	})

	t.Run("should accept secret of exactly 32 bytes", func(t *testing.T) {
		cfg := validConfig()
		cfg.Secret = []byte("12345678901234567890123456789012")

		service, err := New(cfg)

		require.NoError(t, err)
		assert.NotNil(t, service)
	})

	t.Run("should return error for short secret", func(t *testing.T) {
		cfg := validConfig()
		cfg.Secret = []byte("1234567890123456789012345678901")

		service, err := New(cfg)

		assert.ErrorIs(t, err, ErrSecretTooShort)
		assert.Nil(t, service)
	})

	t.Run("should return error for empty secret", func(t *testing.T) {
		cfg := validConfig()
		cfg.Secret = nil

		service, err := New(cfg)

		assert.ErrorIs(t, err, ErrSecretTooShort)
		assert.Nil(t, service)
	})

	t.Run("should return error for zero ttl", func(t *testing.T) {
		cfg := validConfig()
		cfg.TTL = 0

		service, err := New(cfg)

		assert.ErrorIs(t, err, ErrInvalidTTL)
		assert.Nil(t, service)
	})

	t.Run("should return error for negative ttl", func(t *testing.T) {
		cfg := validConfig()
		cfg.TTL = -time.Minute

		service, err := New(cfg)

		assert.ErrorIs(t, err, ErrInvalidTTL)
		assert.Nil(t, service)
	})

	t.Run("should return error for subsecond ttl", func(t *testing.T) {
		cfg := validConfig()
		cfg.TTL = 500 * time.Millisecond

		service, err := New(cfg)

		assert.ErrorIs(t, err, ErrInvalidTTL)
		assert.Nil(t, service)
	})
}

func TestGenerate(t *testing.T) {
	t.Run("should generate valid token", func(t *testing.T) {
		service := newTestService(t)
		userID := uuid.New()

		token, err := service.Generate(userID)

		require.NoError(t, err)
		require.NotEmpty(t, token)

		parsedID, err := service.Parse(token)

		require.NoError(t, err)
		assert.Equal(t, userID, parsedID)
	})

	t.Run("should generate different tokens for different users", func(t *testing.T) {
		service := newTestService(t)

		token1, err := service.Generate(uuid.New())
		require.NoError(t, err)

		token2, err := service.Generate(uuid.New())
		require.NoError(t, err)

		assert.NotEqual(t, token1, token2)
	})

	t.Run("should generate token with correct claims", func(t *testing.T) {
		service := newTestService(t)
		userID := uuid.New()
		before := time.Now()

		tokenString, err := service.Generate(userID)
		require.NoError(t, err)

		claims := &jwt.RegisteredClaims{}
		token, err := jwt.ParseWithClaims(
			tokenString,
			claims,
			func(token *jwt.Token) (any, error) {
				return validConfig().Secret, nil
			},
		)

		require.NoError(t, err)
		require.True(t, token.Valid)
		assert.Equal(t, jwt.SigningMethodHS256, token.Method)
		assert.Equal(t, userID.String(), claims.Subject)
		assert.WithinDuration(t, before, claims.IssuedAt.Time, time.Second)
		assert.WithinDuration(t, before.Add(validConfig().TTL), claims.ExpiresAt.Time, time.Second)
	})
}

func TestParse(t *testing.T) {
	t.Run("should parse valid token", func(t *testing.T) {
		service := newTestService(t)
		userID := uuid.New()

		token, err := service.Generate(userID)
		require.NoError(t, err)

		parsedID, err := service.Parse(token)

		require.NoError(t, err)
		assert.Equal(t, userID, parsedID)
	})

	t.Run("should return error for invalid token", func(t *testing.T) {
		service := newTestService(t)

		userID, err := service.Parse("invalid-token")

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for empty token", func(t *testing.T) {
		service := newTestService(t)

		userID, err := service.Parse("")

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for expired token", func(t *testing.T) {
		service := newTestService(t)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
			Subject:   uuid.NewString(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
		}).SignedString(validConfig().Secret)
		require.NoError(t, err)

		userID, err := service.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for token signed with another secret", func(t *testing.T) {
		issuer := newTestService(t)
		cfg := validConfig()
		cfg.Secret = []byte("another-secret-that-is-at-least-32-bytes")
		service, err := New(cfg)
		require.NoError(t, err)

		token, err := issuer.Generate(uuid.New())
		require.NoError(t, err)

		userID, err := service.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for token signed with unsupported algorithm", func(t *testing.T) {
		service := newTestService(t)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS384, jwt.RegisteredClaims{
			Subject:   uuid.NewString(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		}).SignedString(validConfig().Secret)
		require.NoError(t, err)

		userID, err := service.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for token without expiration", func(t *testing.T) {
		service := newTestService(t)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
			Subject: uuid.NewString(),
		}).SignedString(validConfig().Secret)
		require.NoError(t, err)

		userID, err := service.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for invalid UUID in subject", func(t *testing.T) {
		service := newTestService(t)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
			Subject:   "invalid-uuid",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		}).SignedString(validConfig().Secret)
		require.NoError(t, err)

		userID, err := service.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})
}
