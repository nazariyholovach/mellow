package application

import (
	"context"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type Transactor interface {
	Tx(ctx context.Context, fn func(ctx context.Context) error) error
}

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

type EmailVerificationRepo interface {
	CreateEmailVerification(ctx context.Context, data CreateEmailVerificationData) error
}

type CreateEmailVerificationData struct {
	UserID    kernel.UUID
	CodeHash  string
	ExpiresAt kernel.Timestamp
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

type VerificationCodeIssuer interface {
	Generate() IssuedVerificationCode
	Hash(raw string) string
}

type IssuedVerificationCode struct {
	Value     string
	ExpiresAt kernel.Timestamp
}

type Emailer interface {
	Send(ctx context.Context, to kernel.Email, template string, data any) error
}
