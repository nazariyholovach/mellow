package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

var ErrInvalidCredentials = errors.New("invalid email or password")

type LoginInput struct {
	Email    kernel.Email
	Password string
}

type LoginOutput struct {
	AccessToken           string
	RefreshToken          string
	RefreshTokenExpiresAt kernel.Timestamp
}

type Login struct {
	userReader      UserReader
	authSessionRepo AuthSessionRepo
	hasher          PasswordHasher
	accessIssuer    AccessTokenIssuer
	refreshIssuer   RefreshTokenIssuer
}

func NewLogin(userReader UserReader, authSessionRepo AuthSessionRepo, hasher PasswordHasher, accessIssuer AccessTokenIssuer, refreshIssuer RefreshTokenIssuer) *Login {
	return &Login{
		userReader:      userReader,
		authSessionRepo: authSessionRepo,
		hasher:          hasher,
		accessIssuer:    accessIssuer,
		refreshIssuer:   refreshIssuer,
	}
}

func (l *Login) Execute(ctx context.Context, input LoginInput) (*LoginOutput, error) {
	password := domain.NormalizePassword(input.Password)

	creds, err := l.userReader.GetUserCredentialsByEmail(ctx, input.Email)
	if errors.Is(err, domain.ErrUserNotFound) {
		// Hashing takes as long as comparing, so a missing email answers as slowly as a wrong password.
		_, _ = l.hasher.Hash(password)
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("get user credentials by email: %w", err)
	}

	if creds.PasswordHash == nil {
		// Hashing takes as long as comparing, so an account without a password answers as slowly as a wrong password.
		_, _ = l.hasher.Hash(password)
		return nil, ErrInvalidCredentials
	}

	if err := l.hasher.Compare(password, *creds.PasswordHash); err != nil {
		return nil, ErrInvalidCredentials
	}

	accessToken, err := l.accessIssuer.Generate(creds.UserID)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	refreshToken := l.refreshIssuer.Generate()

	// The password may have been cleared since it was compared, so the session is created only if it is still the same.
	err = l.authSessionRepo.CreateAuthSessionByPasswordHash(ctx, CreateAuthSessionByPasswordHashData{
		UserID:           creds.UserID,
		PasswordHash:     *creds.PasswordHash,
		RefreshTokenHash: l.refreshIssuer.Hash(refreshToken.Value),
		ExpiresAt:        refreshToken.ExpiresAt,
	})
	if errors.Is(err, domain.ErrUserNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("create auth session by password hash: %w", err)
	}

	return &LoginOutput{
		AccessToken:           accessToken.Value,
		RefreshToken:          refreshToken.Value,
		RefreshTokenExpiresAt: refreshToken.ExpiresAt,
	}, nil
}
