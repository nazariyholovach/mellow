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
	Attempts    int
	ResendCount int
	LastSentAt  kernel.Timestamp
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
	verification, err := g.emailVerificationReader.GetEmailVerificationProgressByUserID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("get email verification progress by user id: %w", err)
	}

	return &GetEmailVerificationOutput{
		Attempts:    verification.Attempts,
		ResendCount: verification.ResendCount,
		LastSentAt:  verification.LastSentAt,
	}, nil
}
