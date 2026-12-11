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
		secret := []byte("test-secret")
		ttl := 15 * time.Minute

		service := New(Config{
			Secret: secret,
			TTL:    ttl,
		})

		require.NotNil(t, service)
		assert.Equal(t, secret, service.secret)
		assert.Equal(t, ttl, service.ttl)
	})
}

func TestGenerate(t *testing.T) {
	t.Run("should generate valid token", func(t *testing.T) {
		service := New(Config{
			Secret: []byte("test-secret"),
			TTL:    15 * time.Minute,
		})

		userID := uuid.New()

		token, err := service.Generate(userID)

		require.NoError(t, err)
		require.NotEmpty(t, token)

		parsedID, err := service.Parse(token)

		require.NoError(t, err)
		assert.Equal(t, userID, parsedID)
	})

	t.Run("should generate different tokens for different users", func(t *testing.T) {
		service := New(Config{
			Secret: []byte("test-secret"),
			TTL:    15 * time.Minute,
		})

		token1, err := service.Generate(uuid.New())
		require.NoError(t, err)

		token2, err := service.Generate(uuid.New())
		require.NoError(t, err)

		assert.NotEqual(t, token1, token2)
	})

	t.Run("should generate token with correct claims", func(t *testing.T) {
		service := New(Config{
			Secret: []byte("test-secret"),
			TTL:    15 * time.Minute,
		})

		userID := uuid.New()
		before := time.Now()

		tokenString, err := service.Generate(userID)

		require.NoError(t, err)

		token, err := jwt.ParseWithClaims(
			tokenString,
			&сlaims{},
			func(token *jwt.Token) (any, error) {
				return service.secret, nil
			},
		)

		require.NoError(t, err)
		require.True(t, token.Valid)

		claims, ok := token.Claims.(*сlaims)
		require.True(t, ok)

		assert.Equal(t, userID.String(), claims.Subject)
		assert.WithinDuration(t, before, claims.IssuedAt.Time, time.Second)
		assert.WithinDuration(t, before.Add(service.ttl), claims.ExpiresAt.Time, time.Second)
	})
}

func TestParse(t *testing.T) {
	secret := []byte("test-secret")

	t.Run("should parse valid token", func(t *testing.T) {
		service := New(Config{
			Secret: secret,
			TTL:    15 * time.Minute,
		})

		userID := uuid.New()

		token, err := service.Generate(userID)
		require.NoError(t, err)

		parsedID, err := service.Parse(token)

		require.NoError(t, err)
		assert.Equal(t, userID, parsedID)
	})

	t.Run("should return error for invalid token", func(t *testing.T) {
		service := New(Config{
			Secret: secret,
			TTL:    15 * time.Minute,
		})

		userID, err := service.Parse("invalid-token")

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for empty token", func(t *testing.T) {
		service := New(Config{
			Secret: secret,
			TTL:    15 * time.Minute,
		})

		userID, err := service.Parse("")

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for expired token", func(t *testing.T) {
		service := New(Config{
			Secret: secret,
			TTL:    -time.Minute,
		})

		token, err := service.Generate(uuid.New())
		require.NoError(t, err)

		userID, err := service.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for token signed with another secret", func(t *testing.T) {
		service := New(Config{
			Secret: []byte("another-secret"),
			TTL:    15 * time.Minute,
		})

		issuer := New(Config{
			Secret: secret,
			TTL:    15 * time.Minute,
		})

		token, err := issuer.Generate(uuid.New())
		require.NoError(t, err)

		userID, err := service.Parse(token)

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for token signed with unsupported algorithm", func(t *testing.T) {
		service := New(Config{
			Secret: secret,
			TTL:    15 * time.Minute,
		})

		token := jwt.NewWithClaims(jwt.SigningMethodHS384, jwt.RegisteredClaims{
			Subject:   uuid.NewString(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		})

		tokenString, err := token.SignedString(secret)
		require.NoError(t, err)

		userID, err := service.Parse(tokenString)

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for token without expiration", func(t *testing.T) {
		service := New(Config{
			Secret: secret,
			TTL:    15 * time.Minute,
		})

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
			Subject: uuid.NewString(),
		})

		tokenString, err := token.SignedString(secret)
		require.NoError(t, err)

		userID, err := service.Parse(tokenString)

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})

	t.Run("should return error for invalid UUID in subject", func(t *testing.T) {
		service := New(Config{
			Secret: secret,
			TTL:    15 * time.Minute,
		})

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
			Subject:   "invalid-uuid",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		})

		tokenString, err := token.SignedString(secret)
		require.NoError(t, err)

		userID, err := service.Parse(tokenString)

		assert.ErrorIs(t, err, ErrInvalidToken)
		assert.Equal(t, uuid.Nil, userID)
	})
}
