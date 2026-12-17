package application

import (
	"context"
	"fmt"

	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type GetEmailVerificationInput struct {
	UserID kernel.UUID
}

type GetEmailVerificationOutput struct {
	Email        kernel.Email
	NextResendAt kernel.Timestamp
}

type GetEmailVerification struct {
	emailVerificationReader EmailVerificationReader
}

func NewGetEmailVerification(emailVerificationReader EmailVerificationReader) *GetEmailVerification {
	return &GetEmailVerification{
		emailVerificationReader: emailVerificationReader,
	}
}

func (g *GetEmailVerification) Execute(ctx context.Context, input GetEmailVerificationInput) (*GetEmailVerificationOutput, error) {
	verification, err := g.emailVerificationReader.GetEmailVerificationByUserID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("get email verification by user id: %w", err)
	}

	return &GetEmailVerificationOutput{
		Email:        verification.Email(),
		NextResendAt: verification.NextResendAt(),
	}, nil
}
