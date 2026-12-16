package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

var ErrInvalidVerificationCode = errors.New("invalid verification code")

type VerifyEmailInput struct {
	UserID kernel.UUID
	Code   string
}

type VerifyEmail struct {
	transactor             Transactor
	userRepo               UserRepo
	emailVerificationRepo  EmailVerificationRepo
	verificationCodeIssuer VerificationCodeIssuer
}

func NewVerifyEmail(transactor Transactor, userRepo UserRepo, emailVerificationRepo EmailVerificationRepo, verificationCodeIssuer VerificationCodeIssuer) *VerifyEmail {
	return &VerifyEmail{
		transactor:             transactor,
		userRepo:               userRepo,
		emailVerificationRepo:  emailVerificationRepo,
		verificationCodeIssuer: verificationCodeIssuer,
	}
}

func (v *VerifyEmail) Execute(ctx context.Context, input VerifyEmailInput) error {
	codeHash, err := v.emailVerificationRepo.IncrementEmailVerificationAttemptsByUserID(ctx, input.UserID)
	if errors.Is(err, domain.ErrEmailVerificationNotFound) {
		return ErrInvalidVerificationCode
	}
	if err != nil {
		return fmt.Errorf("increment email verification attempts by user id: %w", err)
	}

	if !v.verificationCodeIssuer.Compare(input.Code, codeHash) {
		return ErrInvalidVerificationCode
	}

	return v.transactor.Tx(ctx, func(ctx context.Context) error {
		err = v.userRepo.VerifyUserEmail(ctx, input.UserID)
		if errors.Is(err, domain.ErrUserNotFound) {
			return ErrInvalidVerificationCode
		}
		if err != nil {
			return fmt.Errorf("verify user email: %w", err)
		}

		if err := v.emailVerificationRepo.DeleteEmailVerificationByUserID(ctx, input.UserID); err != nil {
			return fmt.Errorf("delete email verification by user id: %w", err)
		}

		return nil
	})
}
