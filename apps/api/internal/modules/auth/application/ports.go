package application

import (
	"context"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type UserRepo interface {
	CreateUser(ctx context.Context, data CreateUserData) (*domain.User, error)
}

type CreateUserData struct {
	Email        kernel.Email
	PasswordHash string
}

type UserReader interface {
	GetUserCredentialsByEmail(ctx context.Context, email kernel.Email) (*UserCredentialsProjection, error)
}

type UserCredentialsProjection struct {
	User         *domain.User
	PasswordHash string
}

type AuthSessionRepo interface {
	CreateAuthSession(ctx context.Context, data CreateAuthSessionData) (*domain.AuthSession, error)
	UpdateAuthSessionRefreshToken(ctx context.Context, data UpdateAuthSessionRefreshTokenData) error
	RevokeAuthSessionByRefreshTokenHash(ctx context.Context, data RevokeAuthSessionByRefreshTokenHashData) error
}

type CreateAuthSessionData struct {
	UserID           kernel.UUID
	RefreshTokenHash string
	ExpiresAt        kernel.Timestamp
}

type UpdateAuthSessionRefreshTokenData struct {
	ID                  kernel.UUID
	RefreshTokenHash    string
	ExpiresAt           kernel.Timestamp
	OldRefreshTokenHash string
}

type RevokeAuthSessionByRefreshTokenHashData struct {
	RefreshTokenHash string
}

type AuthSessionReader interface {
	GetAuthSessionByRefreshTokenHash(ctx context.Context, hash string) (*AuthSessionProjection, error)
}

type AuthSessionProjection struct {
	ID     kernel.UUID
	UserID kernel.UUID
}

type PasswordHasher interface {
	Hash(raw string) (string, error)
	Compare(raw, hashed string) error
}

type AccessTokenIssuer interface {
	Generate(userID kernel.UUID) (IssuedAccessToken, error)
}

type IssuedAccessToken struct {
	Value     string
	ExpiresAt kernel.Timestamp
}

type RefreshTokenIssuer interface {
	Generate() IssuedRefreshToken
	Hash(raw string) string
}

type IssuedRefreshToken struct {
	Value     string
	ExpiresAt kernel.Timestamp
}
