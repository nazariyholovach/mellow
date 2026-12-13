package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestLogin(t *testing.T) {
	input := LoginInput{
		Email:    "user@example.com",
		Password: "correct-horse-battery-staple",
	}

	email, err := kernel.NewEmail("user@example.com")
	require.NoError(t, err)

	creds := &UserCredentialsProjection{
		ID:           kernel.GenerateUUID(),
		PasswordHash: "hashed-password",
	}

	expiresAt := kernel.NewTimestamp(time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC))

	createAuthSessionData := CreateAuthSessionData{
		UserID:           creds.ID,
		RefreshTokenHash: "hashed-refresh-token",
		ExpiresAt:        expiresAt,
	}

	t.Run("should create auth session with hashed refresh token and return tokens", func(t *testing.T) {
		userReader := NewMockUserReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		userReader.EXPECT().GetUserCredentialsByEmail(mock.Anything, email).Return(creds, nil)
		hasher.EXPECT().Compare("correct-horse-battery-staple", "hashed-password").Return(nil)
		accessIssuer.EXPECT().Generate(creds.ID).Return("access-token", nil)
		refreshIssuer.EXPECT().Generate().Return("refresh-token")
		refreshIssuer.EXPECT().ExpiresAt().Return(expiresAt)
		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().CreateAuthSession(mock.Anything, createAuthSessionData).Return(&domain.AuthSession{}, nil)

		output, err := NewLogin(userReader, authSessionRepo, hasher, accessIssuer, refreshIssuer).Execute(context.Background(), LoginInput{
			Email:    "  User@Example.COM ",
			Password: "correct-horse-battery-staple",
		})

		require.NoError(t, err)
		assert.Equal(t, &LoginOutput{
			UserID:                creds.ID,
			AccessToken:           "access-token",
			RefreshToken:          "refresh-token",
			RefreshTokenExpiresAt: expiresAt,
		}, output)
	})

	t.Run("should return error for invalid email without looking up user", func(t *testing.T) {
		userReader := NewMockUserReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		output, err := NewLogin(userReader, authSessionRepo, hasher, accessIssuer, refreshIssuer).Execute(context.Background(), LoginInput{
			Email:    "not-an-email",
			Password: "correct-horse-battery-staple",
		})

		assert.ErrorIs(t, err, kernel.ErrInvalidEmail)
		assert.Nil(t, output)
	})

	t.Run("should return invalid credentials when user is not found", func(t *testing.T) {
		userReader := NewMockUserReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		userReader.EXPECT().GetUserCredentialsByEmail(mock.Anything, email).Return(nil, domain.ErrUserNotFound)

		output, err := NewLogin(userReader, authSessionRepo, hasher, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, ErrInvalidCredentials)
		assert.Nil(t, output)
	})

	t.Run("should return user reader error", func(t *testing.T) {
		readerErr := errors.New("reader failed")
		userReader := NewMockUserReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		userReader.EXPECT().GetUserCredentialsByEmail(mock.Anything, email).Return(nil, readerErr)

		output, err := NewLogin(userReader, authSessionRepo, hasher, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, readerErr)
		assert.NotErrorIs(t, err, ErrInvalidCredentials)
		assert.Nil(t, output)
	})

	t.Run("should return invalid credentials when password does not match", func(t *testing.T) {
		userReader := NewMockUserReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		userReader.EXPECT().GetUserCredentialsByEmail(mock.Anything, email).Return(creds, nil)
		hasher.EXPECT().Compare(mock.Anything, mock.Anything).Return(errors.New("mismatch"))

		output, err := NewLogin(userReader, authSessionRepo, hasher, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, ErrInvalidCredentials)
		assert.Nil(t, output)
	})

	t.Run("should return access issuer error without creating auth session", func(t *testing.T) {
		issuerErr := errors.New("sign failed")
		userReader := NewMockUserReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		userReader.EXPECT().GetUserCredentialsByEmail(mock.Anything, email).Return(creds, nil)
		hasher.EXPECT().Compare("correct-horse-battery-staple", "hashed-password").Return(nil)
		accessIssuer.EXPECT().Generate(creds.ID).Return("", issuerErr)

		output, err := NewLogin(userReader, authSessionRepo, hasher, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, issuerErr)
		assert.Nil(t, output)
	})

	t.Run("should return auth session repo error", func(t *testing.T) {
		repoErr := errors.New("repo failed")
		userReader := NewMockUserReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		userReader.EXPECT().GetUserCredentialsByEmail(mock.Anything, email).Return(creds, nil)
		hasher.EXPECT().Compare("correct-horse-battery-staple", "hashed-password").Return(nil)
		accessIssuer.EXPECT().Generate(creds.ID).Return("access-token", nil)
		refreshIssuer.EXPECT().Generate().Return("refresh-token")
		refreshIssuer.EXPECT().ExpiresAt().Return(expiresAt)
		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().CreateAuthSession(mock.Anything, createAuthSessionData).Return(nil, repoErr)

		output, err := NewLogin(userReader, authSessionRepo, hasher, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, repoErr)
		assert.Nil(t, output)
	})
}
