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
	User                  *domain.User
	AccessToken           string
	AccessTokenExpiresAt  kernel.Timestamp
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
	creds, err := l.userReader.GetUserCredentialsByEmail(ctx, input.Email)
	if errors.Is(err, domain.ErrUserNotFound) {
		// Hashing takes as long as comparing, so a missing email answers as slowly as a wrong password.
		_, _ = l.hasher.Hash(input.Password)
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("get user credentials by email: %w", err)
	}

	if err := l.hasher.Compare(input.Password, creds.PasswordHash); err != nil {
		return nil, ErrInvalidCredentials
	}

	accessToken, err := l.accessIssuer.Generate(creds.User.ID())
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}
	accessTokenExpiresAt := l.accessIssuer.ExpiresAt()

	refreshToken := l.refreshIssuer.Generate()
	refreshTokenExpiresAt := l.refreshIssuer.ExpiresAt()

	if _, err := l.authSessionRepo.CreateAuthSession(ctx, CreateAuthSessionData{
		UserID:           creds.User.ID(),
		RefreshTokenHash: l.refreshIssuer.Hash(refreshToken),
		ExpiresAt:        refreshTokenExpiresAt,
	}); err != nil {
		return nil, fmt.Errorf("create auth session: %w", err)
	}

	return &LoginOutput{
		User:                  creds.User,
		AccessToken:           accessToken,
		AccessTokenExpiresAt:  accessTokenExpiresAt,
		RefreshToken:          refreshToken,
		RefreshTokenExpiresAt: refreshTokenExpiresAt,
	}, nil
}
