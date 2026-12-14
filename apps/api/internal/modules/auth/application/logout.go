package application

import (
	"context"
	"fmt"
)

type LogoutInput struct {
	RefreshToken string
}

type Logout struct {
	authSessionRepo AuthSessionRepo
	refreshIssuer   RefreshTokenIssuer
}

func NewLogout(authSessionRepo AuthSessionRepo, refreshIssuer RefreshTokenIssuer) *Logout {
	return &Logout{
		authSessionRepo: authSessionRepo,
		refreshIssuer:   refreshIssuer,
	}
}

func (l *Logout) Execute(ctx context.Context, input LogoutInput) error {
	refreshTokenHash := l.refreshIssuer.Hash(input.RefreshToken)

	err := l.authSessionRepo.RevokeAuthSessionByRefreshTokenHash(ctx, RevokeAuthSessionByRefreshTokenHashData{
		RefreshTokenHash: refreshTokenHash,
	})
	if err != nil {
		return fmt.Errorf("revoke auth session by refresh token hash: %w", err)
	}

	return nil
}
