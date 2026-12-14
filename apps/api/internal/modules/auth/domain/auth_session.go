package domain

import (
	"errors"

	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

var ErrAuthSessionNotFound = errors.New("auth session not found")

type AuthSession struct {
	id        kernel.UUID
	userId    kernel.UUID
	expiresAt kernel.Timestamp
	revokedAt *kernel.Timestamp
	createdAt kernel.Timestamp
}

type RehydrateAuthSessionParams struct {
	ID        kernel.UUID
	UserID    kernel.UUID
	ExpiresAt kernel.Timestamp
	RevokedAt *kernel.Timestamp
	CreatedAt kernel.Timestamp
}

func RehydrateAuthSession(params RehydrateAuthSessionParams) *AuthSession {
	return &AuthSession{
		id:        params.ID,
		userId:    params.UserID,
		expiresAt: params.ExpiresAt,
		revokedAt: params.RevokedAt,
		createdAt: params.CreatedAt,
	}
}
