package domain

import "github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"

type AuthSession struct {
	id               kernel.UUID
	userId           kernel.UUID
	refreshTokenHash string
	expiresAt        kernel.Timestamp
	revokedAt        *kernel.Timestamp
	createdAt        kernel.Timestamp
}

type RehydrateAuthSessionParams struct {
	ID               kernel.UUID
	UserID           kernel.UUID
	RefreshTokenHash string
	ExpiresAt        kernel.Timestamp
	RevokedAt        *kernel.Timestamp
	CreatedAt        kernel.Timestamp
}

func RehydrateAuthSession(params RehydrateAuthSessionParams) *AuthSession {
	return &AuthSession{
		id:               params.ID,
		userId:           params.UserID,
		refreshTokenHash: params.RefreshTokenHash,
		expiresAt:        params.ExpiresAt,
		revokedAt:        params.RevokedAt,
		createdAt:        params.CreatedAt,
	}
}
