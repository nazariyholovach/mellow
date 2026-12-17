package application

import (
	"context"
	"fmt"
	"time"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type ResendEmailVerificationInput struct {
	UserID kernel.UUID
}

type ResendEmailVerificationOutput struct {
	Email        kernel.Email
	NextResendAt kernel.Timestamp
}

type ResendEmailVerification struct {
	transactor              Transactor
	emailVerificationReader EmailVerificationReader
	emailVerificationRepo   EmailVerificationRepo
	verificationCodeIssuer  VerificationCodeIssuer
	emailer                 Emailer
}

func NewResendEmailVerification(transactor Transactor, emailVerificationReader EmailVerificationReader, emailVerificationRepo EmailVerificationRepo, verificationCodeIssuer VerificationCodeIssuer, emailer Emailer) *ResendEmailVerification {
	return &ResendEmailVerification{
		transactor:              transactor,
		emailVerificationReader: emailVerificationReader,
		emailVerificationRepo:   emailVerificationRepo,
		verificationCodeIssuer:  verificationCodeIssuer,
		emailer:                 emailer,
	}
}

func (r *ResendEmailVerification) Execute(ctx context.Context, input ResendEmailVerificationInput) (*ResendEmailVerificationOutput, error) {
	verification, err := r.emailVerificationReader.GetEmailVerificationByUserID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("get email verification by user id: %w", err)
	}

	now := time.Now()
	if now.Before(verification.NextResendAt().Time()) {
		return nil, domain.ErrEmailVerificationResendCooldownActive
	}

	verificationCode := r.verificationCodeIssuer.Generate()
	sentAt := kernel.NewTimestamp(now)

	err = r.transactor.Tx(ctx, func(ctx context.Context) error {
		err := r.emailVerificationRepo.UpdateEmailVerificationCodeByUserID(ctx, UpdateEmailVerificationCodeByUserIDData{
			CodeHash:    r.verificationCodeIssuer.Hash(verificationCode.Value),
			LastSentAt:  sentAt,
			ExpiresAt:   verificationCode.ExpiresAt,
			UserID:      input.UserID,
			ResendCount: verification.ResendCount(),
		})
		if err != nil {
			return fmt.Errorf("update email verification code by user id: %w", err)
		}

		// TODO: Move the send to a background job queue
		err = r.emailer.Send(ctx, verification.Email(), emailVerificationTemplate, struct{ Code string }{
			Code: verificationCode.Value,
		})
		if err != nil {
			return fmt.Errorf("send email verification: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	verification.RecordResend(sentAt)

	return &ResendEmailVerificationOutput{
		Email:        verification.Email(),
		NextResendAt: verification.NextResendAt(),
	}, nil
}
