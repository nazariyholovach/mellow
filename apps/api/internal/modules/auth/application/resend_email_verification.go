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
	emailVerificationReader EmailVerificationReader
	emailVerificationRepo   EmailVerificationRepo
	verificationCodeIssuer  VerificationCodeIssuer
	emailer                 Emailer
}

func NewResendEmailVerification(emailVerificationReader EmailVerificationReader, emailVerificationRepo EmailVerificationRepo, verificationCodeIssuer VerificationCodeIssuer, emailer Emailer) *ResendEmailVerification {
	return &ResendEmailVerification{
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

	err = r.emailVerificationRepo.UpdateEmailVerificationCodeByUserID(ctx, UpdateEmailVerificationCodeByUserIDData{
		CodeHash:    r.verificationCodeIssuer.Hash(verificationCode.Value),
		LastSentAt:  sentAt,
		ExpiresAt:   verificationCode.ExpiresAt,
		UserID:      input.UserID,
		ResendCount: verification.ResendCount(),
	})
	if err != nil {
		return nil, fmt.Errorf("update email verification code by user id: %w", err)
	}

	verification.RecordResend(sentAt)

	go func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()

		// TODO: Log the send error once there is a general logger.
		_ = r.emailer.Send(ctx, verification.Email(), emailVerificationTemplate, struct{ Code string }{
			Code: verificationCode.Value,
		})
	}()

	return &ResendEmailVerificationOutput{
		Email:        verification.Email(),
		NextResendAt: verification.NextResendAt(),
	}, nil
}
