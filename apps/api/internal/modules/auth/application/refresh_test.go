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

func TestRefresh(t *testing.T) {
	input := RefreshInput{
		RefreshToken: "old-refresh-token",
	}

	session := &AuthSessionProjection{
		ID:     kernel.NewUUID(uuid.New()),
		UserID: kernel.NewUUID(uuid.New()),
	}

	accessToken := IssuedAccessToken{
		Value:     "access-token",
		ExpiresAt: kernel.NewTimestamp(time.Date(2026, 12, 13, 10, 15, 0, 0, time.UTC)),
	}
	refreshToken := IssuedRefreshToken{
		Value:     "new-refresh-token",
		ExpiresAt: kernel.NewTimestamp(time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)),
	}

	updateAuthSessionRefreshTokenData := UpdateAuthSessionRefreshTokenData{
		ID:                  session.ID,
		RefreshTokenHash:    "hashed-new-refresh-token",
		ExpiresAt:           refreshToken.ExpiresAt,
		OldRefreshTokenHash: "hashed-old-refresh-token",
	}

	t.Run("should rotate refresh token by hash and return tokens", func(t *testing.T) {
		authSessionReader := NewMockAuthSessionReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		refreshIssuer.EXPECT().Hash("old-refresh-token").Return("hashed-old-refresh-token")
		authSessionReader.EXPECT().GetAuthSessionByRefreshTokenHash(mock.Anything, "hashed-old-refresh-token").Return(session, nil)
		accessIssuer.EXPECT().Generate(session.UserID).Return(accessToken, nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		refreshIssuer.EXPECT().Hash("new-refresh-token").Return("hashed-new-refresh-token")
		authSessionRepo.EXPECT().UpdateAuthSessionRefreshToken(mock.Anything, updateAuthSessionRefreshTokenData).Return(nil)

		output, err := NewRefresh(authSessionReader, authSessionRepo, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		require.NoError(t, err)
		assert.Equal(t, &RefreshOutput{
			RefreshToken:          refreshToken.Value,
			RefreshTokenExpiresAt: refreshToken.ExpiresAt,
			AccessToken:           accessToken.Value,
			AccessTokenExpiresAt:  accessToken.ExpiresAt,
		}, output)
	})

	t.Run("should return invalid refresh token when auth session is not found", func(t *testing.T) {
		authSessionReader := NewMockAuthSessionReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		refreshIssuer.EXPECT().Hash("old-refresh-token").Return("hashed-old-refresh-token")
		authSessionReader.EXPECT().GetAuthSessionByRefreshTokenHash(mock.Anything, "hashed-old-refresh-token").Return(nil, domain.ErrAuthSessionNotFound)

		output, err := NewRefresh(authSessionReader, authSessionRepo, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, ErrInvalidRefreshToken)
		assert.Nil(t, output)
	})

	t.Run("should return auth session reader error", func(t *testing.T) {
		readerErr := errors.New("reader failed")
		authSessionReader := NewMockAuthSessionReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		refreshIssuer.EXPECT().Hash("old-refresh-token").Return("hashed-old-refresh-token")
		authSessionReader.EXPECT().GetAuthSessionByRefreshTokenHash(mock.Anything, "hashed-old-refresh-token").Return(nil, readerErr)

		output, err := NewRefresh(authSessionReader, authSessionRepo, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, readerErr)
		assert.NotErrorIs(t, err, ErrInvalidRefreshToken)
		assert.Nil(t, output)
	})

	t.Run("should return access issuer error without rotating refresh token", func(t *testing.T) {
		issuerErr := errors.New("sign failed")
		authSessionReader := NewMockAuthSessionReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		refreshIssuer.EXPECT().Hash("old-refresh-token").Return("hashed-old-refresh-token")
		authSessionReader.EXPECT().GetAuthSessionByRefreshTokenHash(mock.Anything, "hashed-old-refresh-token").Return(session, nil)
		accessIssuer.EXPECT().Generate(session.UserID).Return(IssuedAccessToken{}, issuerErr)

		output, err := NewRefresh(authSessionReader, authSessionRepo, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, issuerErr)
		assert.Nil(t, output)
	})

	t.Run("should return invalid refresh token when auth session was rotated or expired meanwhile", func(t *testing.T) {
		authSessionReader := NewMockAuthSessionReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		refreshIssuer.EXPECT().Hash("old-refresh-token").Return("hashed-old-refresh-token")
		authSessionReader.EXPECT().GetAuthSessionByRefreshTokenHash(mock.Anything, "hashed-old-refresh-token").Return(session, nil)
		accessIssuer.EXPECT().Generate(session.UserID).Return(accessToken, nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		refreshIssuer.EXPECT().Hash("new-refresh-token").Return("hashed-new-refresh-token")
		authSessionRepo.EXPECT().UpdateAuthSessionRefreshToken(mock.Anything, updateAuthSessionRefreshTokenData).Return(domain.ErrAuthSessionNotFound)

		output, err := NewRefresh(authSessionReader, authSessionRepo, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, ErrInvalidRefreshToken)
		assert.Nil(t, output)
	})

	t.Run("should return auth session repo error", func(t *testing.T) {
		repoErr := errors.New("repo failed")
		authSessionReader := NewMockAuthSessionReader(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		refreshIssuer.EXPECT().Hash("old-refresh-token").Return("hashed-old-refresh-token")
		authSessionReader.EXPECT().GetAuthSessionByRefreshTokenHash(mock.Anything, "hashed-old-refresh-token").Return(session, nil)
		accessIssuer.EXPECT().Generate(session.UserID).Return(accessToken, nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		refreshIssuer.EXPECT().Hash("new-refresh-token").Return("hashed-new-refresh-token")
		authSessionRepo.EXPECT().UpdateAuthSessionRefreshToken(mock.Anything, updateAuthSessionRefreshTokenData).Return(repoErr)

		output, err := NewRefresh(authSessionReader, authSessionRepo, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, repoErr)
		assert.NotErrorIs(t, err, ErrInvalidRefreshToken)
		assert.Nil(t, output)
	})
}
