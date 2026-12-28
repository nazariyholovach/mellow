package application

import (
	"context"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type Transactor interface {
	Tx(ctx context.Context, fn func(ctx context.Context) error) error
}

type UserReader interface {
	GetUser(ctx context.Context, id kernel.UUID) (*domain.User, error)
	GetUserByEmail(ctx context.Context, email kernel.Email) (*domain.User, error)
	GetUserCredentialsByEmail(ctx context.Context, email kernel.Email) (*UserCredentialsProjection, error)
}

type UserCredentialsProjection struct {
	UserID       kernel.UUID
	PasswordHash *string
}

type UserRepo interface {
	CreateUser(ctx context.Context, data CreateUserData) (kernel.UUID, error)
	CreateVerifiedUser(ctx context.Context, email kernel.Email) (kernel.UUID, error)
	VerifyUserEmail(ctx context.Context, id kernel.UUID) error
	VerifyUserEmailAndClearPassword(ctx context.Context, id kernel.UUID) error
}

type CreateUserData struct {
	Email        kernel.Email
	PasswordHash string
}

type EmailVerificationReader interface {
	GetEmailVerificationByUserID(ctx context.Context, userID kernel.UUID) (*domain.EmailVerification, error)
}

type EmailVerificationRepo interface {
	CreateEmailVerification(ctx context.Context, data CreateEmailVerificationData) error
	IncrementEmailVerificationAttemptsByUserID(ctx context.Context, userID kernel.UUID) (string, error)
	UpdateEmailVerificationCodeByUserID(ctx context.Context, data UpdateEmailVerificationCodeByUserIDData) error
	DeleteEmailVerificationByUserID(ctx context.Context, userID kernel.UUID) error
}

type CreateEmailVerificationData struct {
	UserID    kernel.UUID
	CodeHash  string
	ExpiresAt kernel.Timestamp
}

type UpdateEmailVerificationCodeByUserIDData struct {
	CodeHash    string
	LastSentAt  kernel.Timestamp
	ExpiresAt   kernel.Timestamp
	UserID      kernel.UUID
	ResendCount int
}

type AuthSessionReader interface {
	GetAuthSessionByRefreshTokenHash(ctx context.Context, hash string) (*AuthSessionProjection, error)
}

type AuthSessionProjection struct {
	ID     kernel.UUID
	UserID kernel.UUID
}

type AuthSessionRepo interface {
	CreateAuthSession(ctx context.Context, data CreateAuthSessionData) error
	CreateAuthSessionByPasswordHash(ctx context.Context, data CreateAuthSessionByPasswordHashData) error
	UpdateAuthSessionRefreshToken(ctx context.Context, data UpdateAuthSessionRefreshTokenData) error
	RevokeAuthSessionByRefreshTokenHash(ctx context.Context, data RevokeAuthSessionByRefreshTokenHashData) error
	RevokeAuthSessionsByUserID(ctx context.Context, userID kernel.UUID) error
}

type CreateAuthSessionData struct {
	UserID           kernel.UUID
	RefreshTokenHash string
	ExpiresAt        kernel.Timestamp
}

type CreateAuthSessionByPasswordHashData struct {
	UserID           kernel.UUID
	PasswordHash     string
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

type OAuthAccountReader interface {
	GetUserIDByOAuthAccount(ctx context.Context, provider domain.OAuthProviderName, providerUserID string) (kernel.UUID, error)
}

type OAuthAccountRepo interface {
	CreateOAuthAccount(ctx context.Context, data CreateOAuthAccountData) error
}

type CreateOAuthAccountData struct {
	UserID         kernel.UUID
	Provider       domain.OAuthProviderName
	ProviderUserID string
}

type PasswordHasher interface {
	Hash(raw string) (string, error)
	Compare(raw, hashed string) error
}

type AccessTokenIssuer interface {
	Generate(userID kernel.UUID) (IssuedAccessToken, error)
}

type IssuedAccessToken struct {
	Value string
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
	Compare(raw, hashed string) bool
}

type IssuedVerificationCode struct {
	Value     string
	ExpiresAt kernel.Timestamp
}

type OAuthProvider interface {
	GetUser(ctx context.Context, code, verifier string) (*OAuthUserProjection, error)
	AuthURL(state, verifier string) string
}

type OAuthUserProjection struct {
	ProviderUserID string
	Email          kernel.Email
	EmailVerified  bool
}

type Emailer interface {
	Send(ctx context.Context, to kernel.Email, template string, data any) error
}

const emailVerificationTemplate = "email_verification"
