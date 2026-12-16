package application

import (
	"context"
	"fmt"
	"time"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

const emailVerificationTemplate = "email_verification"

type RegisterInput struct {
	Email    kernel.Email
	Password string
}

type RegisterOutput struct {
	User *domain.User
}

type Register struct {
	transactor             Transactor
	userRepo               UserRepo
	emailVerificationRepo  EmailVerificationRepo
	hasher                 PasswordHasher
	verificationCodeIssuer VerificationCodeIssuer
	emailer                Emailer
}

func NewRegister(transactor Transactor, userRepo UserRepo, emailVerificationRepo EmailVerificationRepo, hasher PasswordHasher, verificationCodeIssuer VerificationCodeIssuer, emailer Emailer) *Register {
	return &Register{
		transactor:             transactor,
		userRepo:               userRepo,
		emailVerificationRepo:  emailVerificationRepo,
		hasher:                 hasher,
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

	var user *domain.User
	var verificationCode IssuedVerificationCode

	err = r.transactor.Tx(ctx, func(ctx context.Context) error {
		user, err = r.userRepo.CreateUser(ctx, CreateUserData{
			Email:        input.Email,
			PasswordHash: passwordHash,
		})
		if err != nil {
			return fmt.Errorf("create user: %w", err)
		}

		verificationCode = r.verificationCodeIssuer.Generate()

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
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()

		// TODO: Log the send error once there is a general logger.
		_ = r.emailer.Send(ctx, user.Email(), emailVerificationTemplate, struct{ Code string }{
			Code: verificationCode.Value,
		})
	}()

	return &RegisterOutput{
		User: user,
	}, nil
}
