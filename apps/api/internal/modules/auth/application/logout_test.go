package application

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestLogout(t *testing.T) {
	input := LogoutInput{
		RefreshToken: "refresh-token",
	}

	revokeAuthSessionData := RevokeAuthSessionByRefreshTokenHashData{
		RefreshTokenHash: "hashed-refresh-token",
	}

	t.Run("should revoke auth session by refresh token hash", func(t *testing.T) {
		authSessionRepo := NewMockAuthSessionRepo(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().RevokeAuthSessionByRefreshTokenHash(mock.Anything, revokeAuthSessionData).Return(nil)

		err := NewLogout(authSessionRepo, refreshIssuer).Execute(context.Background(), input)

		require.NoError(t, err)
	})

	t.Run("should return auth session repo error", func(t *testing.T) {
		repoErr := errors.New("repo failed")
		authSessionRepo := NewMockAuthSessionRepo(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().RevokeAuthSessionByRefreshTokenHash(mock.Anything, revokeAuthSessionData).Return(repoErr)

		err := NewLogout(authSessionRepo, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, repoErr)
	})
}
