package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestLogin(t *testing.T) {
	email, err := kernel.NewEmail("user@example.com")
	require.NoError(t, err)

	input := LoginInput{
		Email:    email,
		Password: "correct-horse-battery-staple",
	}

	userID := kernel.NewUUID(uuid.New())

	creds := &UserCredentialsProjection{
		UserID:       userID,
		PasswordHash: new("hashed-password"),
	}

	accessToken := IssuedAccessToken{
		Value: "access-token",
	}
	refreshToken := IssuedRefreshToken{
		Value:     "refresh-token",
		ExpiresAt: kernel.NewTimestamp(time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)),
	}

	createAuthSessionData := CreateAuthSessionByPasswordHashData{
		UserID:           userID,
		PasswordHash:     "hashed-password",
		RefreshTokenHash: "hashed-refresh-token",
		ExpiresAt:        refreshToken.ExpiresAt,
	}

	t.Run("should create auth session with hashed refresh token and return tokens", func(t *testing.T) {
		userReader := NewMockUserReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		userReader.EXPECT().GetUserCredentialsByEmail(mock.Anything, email).Return(creds, nil)
		hasher.EXPECT().Compare("correct-horse-battery-staple", "hashed-password").Return(nil)
		accessIssuer.EXPECT().Generate(userID).Return(accessToken, nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().CreateAuthSessionByPasswordHash(mock.Anything, createAuthSessionData).Return(nil)

		output, err := NewLogin(userReader, authSessionRepo, hasher, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		require.NoError(t, err)
		assert.Equal(t, &LoginOutput{
			AccessToken:           accessToken.Value,
			RefreshToken:          refreshToken.Value,
			RefreshTokenExpiresAt: refreshToken.ExpiresAt,
		}, output)
	})

	t.Run("should compare trimmed password", func(t *testing.T) {
		userReader := NewMockUserReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		userReader.EXPECT().GetUserCredentialsByEmail(mock.Anything, email).Return(creds, nil)
		hasher.EXPECT().Compare("correct-horse-battery-staple", "hashed-password").Return(nil)
		accessIssuer.EXPECT().Generate(userID).Return(accessToken, nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().CreateAuthSessionByPasswordHash(mock.Anything, createAuthSessionData).Return(nil)

		_, err := NewLogin(userReader, authSessionRepo, hasher, accessIssuer, refreshIssuer).Execute(context.Background(), LoginInput{
			Email:    email,
			Password: "  correct-horse-battery-staple  ",
		})

		require.NoError(t, err)
	})

	t.Run("should hash password and return invalid credentials when user is not found", func(t *testing.T) {
		userReader := NewMockUserReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		userReader.EXPECT().GetUserCredentialsByEmail(mock.Anything, email).Return(nil, domain.ErrUserNotFound)
		hasher.EXPECT().Hash("correct-horse-battery-staple").Return("hashed-password", nil)

		output, err := NewLogin(userReader, authSessionRepo, hasher, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, ErrInvalidCredentials)
		assert.Nil(t, output)
	})

	t.Run("should hash password and return invalid credentials when user has no password", func(t *testing.T) {
		userReader := NewMockUserReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		userReader.EXPECT().GetUserCredentialsByEmail(mock.Anything, email).Return(&UserCredentialsProjection{UserID: userID}, nil)
		hasher.EXPECT().Hash("correct-horse-battery-staple").Return("hashed-password", nil)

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
		accessIssuer.EXPECT().Generate(userID).Return(IssuedAccessToken{}, issuerErr)

		output, err := NewLogin(userReader, authSessionRepo, hasher, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, issuerErr)
		assert.Nil(t, output)
	})

	t.Run("should return invalid credentials when password changed after it was compared", func(t *testing.T) {
		userReader := NewMockUserReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		userReader.EXPECT().GetUserCredentialsByEmail(mock.Anything, email).Return(creds, nil)
		hasher.EXPECT().Compare("correct-horse-battery-staple", "hashed-password").Return(nil)
		accessIssuer.EXPECT().Generate(userID).Return(accessToken, nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().CreateAuthSessionByPasswordHash(mock.Anything, createAuthSessionData).Return(domain.ErrUserNotFound)

		output, err := NewLogin(userReader, authSessionRepo, hasher, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, ErrInvalidCredentials)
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
		accessIssuer.EXPECT().Generate(userID).Return(accessToken, nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().CreateAuthSessionByPasswordHash(mock.Anything, createAuthSessionData).Return(repoErr)

		output, err := NewLogin(userReader, authSessionRepo, hasher, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, repoErr)
		assert.Nil(t, output)
	})
}
