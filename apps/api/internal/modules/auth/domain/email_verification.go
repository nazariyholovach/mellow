package domain

import (
	"errors"
	"time"

	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

var (
	ErrEmailVerificationNotFound             = errors.New("email verification not found")
	ErrEmailAlreadyVerified                  = errors.New("email already verified")
	ErrEmailVerificationResendCooldownActive = errors.New("email verification resend cooldown active")
)

const (
	MinResendCooldown          = time.Minute
	MaxResendCooldown          = 30 * time.Minute
	maxResendCooldownDoublings = 5
)

type EmailVerification struct {
	userID      kernel.UUID
	email       kernel.Email
	resendCount int
	lastSentAt  kernel.Timestamp
}

type RehydrateEmailVerificationParams struct {
	UserID      kernel.UUID
	Email       kernel.Email
	ResendCount int
	LastSentAt  kernel.Timestamp
}

func RehydrateEmailVerification(params RehydrateEmailVerificationParams) *EmailVerification {
	return &EmailVerification{
		userID:      params.UserID,
		email:       params.Email,
		resendCount: params.ResendCount,
		lastSentAt:  params.LastSentAt,
	}
}

func (v *EmailVerification) UserID() kernel.UUID {
	return v.userID
}

func (v *EmailVerification) Email() kernel.Email {
	return v.email
}

func (v *EmailVerification) ResendCount() int {
	return v.resendCount
}

func (v *EmailVerification) RecordResend(sentAt kernel.Timestamp) {
	v.resendCount++
	v.lastSentAt = sentAt
}

func (v *EmailVerification) NextResendAt() kernel.Timestamp {
	cooldown := min(MinResendCooldown<<min(v.resendCount, maxResendCooldownDoublings), MaxResendCooldown)

	return kernel.NewTimestamp(v.lastSentAt.Time().Add(cooldown))
}
