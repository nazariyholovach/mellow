package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

var ErrInvalidRefreshToken = errors.New("invalid refresh token")

type RefreshInput struct {
	RefreshToken string
}

type RefreshOutput struct {
	RefreshToken          string
	RefreshTokenExpiresAt kernel.Timestamp
	AccessToken           string
	AccessTokenExpiresAt  kernel.Timestamp
}

type Refresh struct {
	authReader    AuthSessionReader
	authRepo      AuthSessionRepo
	accessIssuer  AccessTokenIssuer
	refreshIssuer RefreshTokenIssuer
}

func NewRefresh(authReader AuthSessionReader, authRepo AuthSessionRepo, accessIssuer AccessTokenIssuer, refreshIssuer RefreshTokenIssuer) *Refresh {
	return &Refresh{
		authReader:    authReader,
		authRepo:      authRepo,
		accessIssuer:  accessIssuer,
		refreshIssuer: refreshIssuer,
	}
}

func (r *Refresh) Execute(ctx context.Context, input RefreshInput) (*RefreshOutput, error) {
	oldRefreshTokenHash := r.refreshIssuer.Hash(input.RefreshToken)

	session, err := r.authReader.GetAuthSessionByRefreshTokenHash(ctx, oldRefreshTokenHash)
	if errors.Is(err, domain.ErrAuthSessionNotFound) {
		return nil, ErrInvalidRefreshToken
	}
	if err != nil {
		return nil, fmt.Errorf("get auth session by refresh token hash: %w", err)
	}

	accessToken, err := r.accessIssuer.Generate(session.UserID)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	refreshToken := r.refreshIssuer.Generate()
	refreshTokenHash := r.refreshIssuer.Hash(refreshToken.Value)

	err = r.authRepo.UpdateAuthSessionRefreshToken(ctx, UpdateAuthSessionRefreshTokenData{
		ID:                  session.ID,
		RefreshTokenHash:    refreshTokenHash,
		ExpiresAt:           refreshToken.ExpiresAt,
		OldRefreshTokenHash: oldRefreshTokenHash,
	})
	if errors.Is(err, domain.ErrAuthSessionNotFound) {
		return nil, ErrInvalidRefreshToken
	}
	if err != nil {
		return nil, fmt.Errorf("update auth session refresh token: %w", err)
	}

	return &RefreshOutput{
		RefreshToken:          refreshToken.Value,
		RefreshTokenExpiresAt: refreshToken.ExpiresAt,
		AccessToken:           accessToken.Value,
		AccessTokenExpiresAt:  accessToken.ExpiresAt,
	}, nil
}
