package application

import (
	"context"
	"fmt"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type RegisterInput struct {
	Email    kernel.Email
	Password string
}

type RegisterOutput struct {
	User                  *domain.User
	AccessToken           string
	AccessTokenExpiresAt  kernel.Timestamp
	RefreshToken          string
	RefreshTokenExpiresAt kernel.Timestamp
}

type Register struct {
	transactor             Transactor
	userRepo               UserRepo
	authSessionRepo        AuthSessionRepo
	emailVerificationRepo  EmailVerificationRepo
	hasher                 PasswordHasher
	accessIssuer           AccessTokenIssuer
	refreshIssuer          RefreshTokenIssuer
	verificationCodeIssuer VerificationCodeIssuer
	emailer                Emailer
}

func NewRegister(transactor Transactor, userRepo UserRepo, authSessionRepo AuthSessionRepo, emailVerificationRepo EmailVerificationRepo, hasher PasswordHasher, accessIssuer AccessTokenIssuer, refreshIssuer RefreshTokenIssuer, verificationCodeIssuer VerificationCodeIssuer, emailer Emailer) *Register {
	return &Register{
		transactor:             transactor,
		userRepo:               userRepo,
		authSessionRepo:        authSessionRepo,
		emailVerificationRepo:  emailVerificationRepo,
		hasher:                 hasher,
		accessIssuer:           accessIssuer,
		refreshIssuer:          refreshIssuer,
		verificationCodeIssuer: verificationCodeIssuer,
		emailer:                emailer,
	}
}

func (r *Register) Execute(ctx context.Context, input RegisterInput) (*RegisterOutput, error) {
	password, err := domain.NewPassword(input.Password)
	if err != nil {
		return nil, fmt.Errorf("validate password: %w", err)
	}

	passwordHash, err := r.hasher.Hash(password.Plaintext())
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	refreshToken := r.refreshIssuer.Generate()
	verificationCode := r.verificationCodeIssuer.Generate()

	var user *domain.User
	var accessToken IssuedAccessToken

	err = r.transactor.Tx(ctx, func(ctx context.Context) error {
		user, err = r.userRepo.CreateUser(ctx, CreateUserData{
			Email:        input.Email,
			PasswordHash: passwordHash,
		})
		if err != nil {
			return fmt.Errorf("create user: %w", err)
		}

		accessToken, err = r.accessIssuer.Generate(user.ID())
		if err != nil {
			return fmt.Errorf("generate access token: %w", err)
		}

		err = r.authSessionRepo.CreateAuthSession(ctx, CreateAuthSessionData{
			UserID:           user.ID(),
			RefreshTokenHash: r.refreshIssuer.Hash(refreshToken.Value),
			ExpiresAt:        refreshToken.ExpiresAt,
		})
		if err != nil {
			return fmt.Errorf("create auth session: %w", err)
		}

		err = r.emailVerificationRepo.CreateEmailVerification(ctx, CreateEmailVerificationData{
			UserID:    user.ID(),
			CodeHash:  r.verificationCodeIssuer.Hash(verificationCode.Value),
			ExpiresAt: verificationCode.ExpiresAt,
		})
		if err != nil {
			return fmt.Errorf("create email verification: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	go func() {
		// TODO: Log the send error once there is a general logger.
		_ = r.emailer.Send(context.WithoutCancel(ctx), user.Email(), emailVerificationTemplate, struct{ Code string }{
			Code: verificationCode.Value,
		})
	}()

	return &RegisterOutput{
		User:                  user,
		AccessToken:           accessToken.Value,
		AccessTokenExpiresAt:  accessToken.ExpiresAt,
		RefreshToken:          refreshToken.Value,
		RefreshTokenExpiresAt: refreshToken.ExpiresAt,
	}, nil
}
