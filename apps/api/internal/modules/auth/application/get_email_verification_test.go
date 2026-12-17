package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetEmailVerification(t *testing.T) {
	email, err := kernel.NewEmail("user@example.com")
	require.NoError(t, err)

	input := GetEmailVerificationInput{
		UserID: kernel.NewUUID(uuid.New()),
	}

	verification := domain.RehydrateEmailVerification(domain.RehydrateEmailVerificationParams{
		UserID:      input.UserID,
		Email:       email,
		ResendCount: 1,
		LastSentAt:  kernel.NewTimestamp(time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)),
	})

	t.Run("should return email verification by user id", func(t *testing.T) {
		emailVerificationReader := NewMockEmailVerificationReader(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(verification, nil)

		output, err := NewGetEmailVerification(emailVerificationReader).Execute(context.Background(), input)

		require.NoError(t, err)
		assert.Equal(t, &GetEmailVerificationOutput{
			Email:        email,
			NextResendAt: kernel.NewTimestamp(time.Date(2026, 12, 17, 10, 2, 0, 0, time.UTC)),
		}, output)
	})

	t.Run("should return email verification not found", func(t *testing.T) {
		emailVerificationReader := NewMockEmailVerificationReader(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(nil, domain.ErrEmailVerificationNotFound)

		output, err := NewGetEmailVerification(emailVerificationReader).Execute(context.Background(), input)

		assert.ErrorIs(t, err, domain.ErrEmailVerificationNotFound)
		assert.Nil(t, output)
	})

	t.Run("should return email already verified", func(t *testing.T) {
		emailVerificationReader := NewMockEmailVerificationReader(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(nil, domain.ErrEmailAlreadyVerified)

		output, err := NewGetEmailVerification(emailVerificationReader).Execute(context.Background(), input)

		assert.ErrorIs(t, err, domain.ErrEmailAlreadyVerified)
		assert.Nil(t, output)
	})

	t.Run("should return email verification reader error", func(t *testing.T) {
		readerErr := errors.New("reader failed")
		emailVerificationReader := NewMockEmailVerificationReader(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(nil, readerErr)

		output, err := NewGetEmailVerification(emailVerificationReader).Execute(context.Background(), input)

		assert.ErrorIs(t, err, readerErr)
		assert.Nil(t, output)
	})
}
