package jwt

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Run("should initialize service with config", func(t *testing.T) {
		service, err := New(Config{
			Secret: []byte("test-secret-that-is-at-least-32-bytes"),
			TTL:    15 * time.Minute,
		})

		require.NoError(t, err)
		require.NotNil(t, service)
		assert.Equal(t, []byte("test-secret-that-is-at-least-32-bytes"), service.secret)
		assert.Equal(t, 15*time.Minute, service.ttl)
	})

	t.Run("should accept secret of exactly 32 bytes", func(t *testing.T) {
		service, err := New(Config{
			Secret: []byte("12345678901234567890123456789012"),
			TTL:    15 * time.Minute,
		})

		require.NoError(t, err)
		assert.NotNil(t, service)
	})

	t.Run("should return error for short secret", func(t *testing.T) {
		service, err := New(Config{
			Secret: []byte("1234567890123456789012345678901"),
			TTL:    15 * time.Minute,
		})

		assert.ErrorIs(t, err, ErrSecretTooShort)
		assert.Nil(t, service)
	})

	t.Run("should return error for empty secret", func(t *testing.T) {
		service, err := New(Config{
			Secret: nil,
			TTL:    15 * time.Minute,
		})

		assert.ErrorIs(t, err, ErrSecretTooShort)
		assert.Nil(t, service)
	})

	t.Run("should return error for zero ttl", func(t *testing.T) {
		service, err := New(Config{
			Secret: []byte("test-secret-that-is-at-least-32-bytes"),
			TTL:    0,
		})

		assert.ErrorIs(t, err, ErrInvalidTTL)
		assert.Nil(t, service)
	})

	t.Run("should return error for negative ttl", func(t *testing.T) {
		service, err := New(Config{
			Secret: []byte("test-secret-that-is-at-least-32-bytes"),
			TTL:    -time.Minute,
		})

		assert.ErrorIs(t, err, ErrInvalidTTL)
		assert.Nil(t, service)
	})
}

func TestGenerate(t *testing.T) {
	t.Run("should generate valid token", func(t *testing.T) {
		service, err := New(Config{Secret: []byte("test-secret-that-is-at-least-32-bytes"), TTL: 15 * time.Minute})
		require.NoError(t, err)
		userID := uuid.New()

		token, err := service.Generate(userID)

		require.NoError(t, err)
		require.NotEmpty(t, token)

		parsedID, err := service.Parse(token)

		require.NoError(t, err)
		assert.Equal(t, userID, parsedID)
	})

	t.Run("should generate different tokens for different users", func(t *testing.T) {
		service, err := New(Config{Secret: []byte("test-secret-that-is-at-least-32-bytes"), TTL: 15 * time.Minute})
		require.NoError(t, err)

		token1, err := service.Generate(uuid.New())
		require.NoError(t, err)

		token2, err := service.Generate(uuid.New())
		require.NoError(t, err)

		assert.NotEqual(t, token1, token2)
	})

	t.Run("should generate token with correct claims", func(t *testing.T) {
		service, err := New(Config{Secret: []byte("test-secret-that-is-at-least-32-bytes"), TTL: 15 * time.Minute})
		require.NoError(t, err)
		userID := uuid.New()
		before := time.Now()

		tokenString, err := service.Generate(userID)
		require.NoError(t, err)

		claims := &jwt.RegisteredClaims{}
		token, err := jwt.ParseWithClaims(
			tokenString,
			claims,
			func(token *jwt.Token) (any, error) {
				return []byte("test-secret-that-is-at-least-32-bytes"), nil
			},
		)

		require.NoError(t, err)
		require.True(t, token.Valid)
		assert.Equal(t, jwt.SigningMethodHS256, token.Method)
		assert.Equal(t, userID.String(), claims.Subject)
		assert.WithinDuration(t, before, claims.IssuedAt.Time, time.Second)
		assert.WithinDuration(t, before.Add(15*time.Minute), claims.ExpiresAt.Time, time.Second)
	})
}

func TestParse(t *testing.T) {
	t.Run("should parse valid token", func(t *testing.T) {
		service, err := New(Config{Secret: []byte("test-secret-that-is-at-least-32-bytes"), TTL: 15 * time.Minute})
		require.NoError(t, err)
		userID := uuid.New()

		token, err := service.Generate(userID)
		require.NoError(t, err)

		parsedID, err := service.Parse(token)

		require.NoError(t, err)
		assert.Equal(t, userID, parsedID)
	})

	t.Run("should return error for invalid token", func(t *testing.T) {
		service, err := New(Config{Secret: []byte("test-secret-that-is-at-least-32-bytes"), TTL: 15 * time.Minute})
		require.NoError(t, err)

		userID, err := service.Parse("invalid-token")

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for empty token", func(t *testing.T) {
		service, err := New(Config{Secret: []byte("test-secret-that-is-at-least-32-bytes"), TTL: 15 * time.Minute})
		require.NoError(t, err)

		userID, err := service.Parse("")

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for expired token", func(t *testing.T) {
		service, err := New(Config{Secret: []byte("test-secret-that-is-at-least-32-bytes"), TTL: 15 * time.Minute})
		require.NoError(t, err)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
			Subject:   uuid.NewString(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
		}).SignedString([]byte("test-secret-that-is-at-least-32-bytes"))
		require.NoError(t, err)

		userID, err := service.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for token signed with another secret", func(t *testing.T) {
		issuer, err := New(Config{Secret: []byte("test-secret-that-is-at-least-32-bytes"), TTL: 15 * time.Minute})
		require.NoError(t, err)
		service, err := New(Config{Secret: []byte("another-secret-that-is-at-least-32-bytes"), TTL: 15 * time.Minute})
		require.NoError(t, err)

		token, err := issuer.Generate(uuid.New())
		require.NoError(t, err)

		userID, err := service.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for token signed with unsupported algorithm", func(t *testing.T) {
		service, err := New(Config{Secret: []byte("test-secret-that-is-at-least-32-bytes"), TTL: 15 * time.Minute})
		require.NoError(t, err)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS384, jwt.RegisteredClaims{
			Subject:   uuid.NewString(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		}).SignedString([]byte("test-secret-that-is-at-least-32-bytes"))
		require.NoError(t, err)

		userID, err := service.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for token without expiration", func(t *testing.T) {
		service, err := New(Config{Secret: []byte("test-secret-that-is-at-least-32-bytes"), TTL: 15 * time.Minute})
		require.NoError(t, err)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
			Subject: uuid.NewString(),
		}).SignedString([]byte("test-secret-that-is-at-least-32-bytes"))
		require.NoError(t, err)

		userID, err := service.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for invalid UUID in subject", func(t *testing.T) {
		service, err := New(Config{Secret: []byte("test-secret-that-is-at-least-32-bytes"), TTL: 15 * time.Minute})
		require.NoError(t, err)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
			Subject:   "invalid-uuid",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		}).SignedString([]byte("test-secret-that-is-at-least-32-bytes"))
		require.NoError(t, err)

		userID, err := service.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})
}
