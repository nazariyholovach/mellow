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

func TestResendEmailVerification(t *testing.T) {
	email, err := kernel.NewEmail("user@example.com")
	require.NoError(t, err)

	input := ResendEmailVerificationInput{
		UserID: kernel.NewUUID(uuid.New()),
	}

	cooledDownVerificationParams := domain.RehydrateEmailVerificationParams{
		UserID:      input.UserID,
		Email:       email,
		ResendCount: 1,
		LastSentAt:  kernel.NewTimestamp(time.Now().Add(-time.Hour)),
	}

	coolingDownVerification := domain.RehydrateEmailVerification(domain.RehydrateEmailVerificationParams{
		UserID:      input.UserID,
		Email:       email,
		ResendCount: 1,
		LastSentAt:  kernel.NewTimestamp(time.Now()),
	})

	verificationCode := IssuedVerificationCode{
		Value:     "012345",
		ExpiresAt: kernel.NewTimestamp(time.Date(2026, 12, 17, 10, 15, 0, 0, time.UTC)),
	}

	t.Run("should update the code, send it and return the next resend time", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		var updateData UpdateEmailVerificationCodeByUserIDData

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).
			Return(domain.RehydrateEmailVerification(cooledDownVerificationParams), nil)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		verificationCodeIssuer.EXPECT().Generate().Return(verificationCode)
		verificationCodeIssuer.EXPECT().Hash("012345").Return("hashed-code")
		emailVerificationRepo.EXPECT().UpdateEmailVerificationCodeByUserID(mock.Anything, mock.Anything).
			Run(func(ctx context.Context, data UpdateEmailVerificationCodeByUserIDData) {
				updateData = data
			}).
			Return(nil)
		emailer.EXPECT().Send(mock.Anything, email, emailVerificationTemplate, struct{ Code string }{Code: "012345"}).Return(nil)

		before := time.Now()

		output, err := NewResendEmailVerification(transactor, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		require.NoError(t, err)
		assert.WithinRange(t, updateData.LastSentAt.Time(), before.Add(-time.Millisecond), time.Now())
		assert.Equal(t, UpdateEmailVerificationCodeByUserIDData{
			CodeHash:    "hashed-code",
			LastSentAt:  updateData.LastSentAt,
			ExpiresAt:   verificationCode.ExpiresAt,
			UserID:      input.UserID,
			ResendCount: 1,
		}, updateData)
		assert.Equal(t, &ResendEmailVerificationOutput{
			Email:        email,
			NextResendAt: kernel.NewTimestamp(updateData.LastSentAt.Time().Add(4 * time.Minute)),
		}, output)
	})

	t.Run("should return email verification not found", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(nil, domain.ErrEmailVerificationNotFound)

		output, err := NewResendEmailVerification(transactor, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, domain.ErrEmailVerificationNotFound)
		assert.Nil(t, output)
	})

	t.Run("should return email already verified", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(nil, domain.ErrEmailAlreadyVerified)

		output, err := NewResendEmailVerification(transactor, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, domain.ErrEmailAlreadyVerified)
		assert.Nil(t, output)
	})

	t.Run("should return email verification reader error", func(t *testing.T) {
		readerErr := errors.New("reader failed")
		transactor := NewMockTransactor(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(nil, readerErr)

		output, err := NewResendEmailVerification(transactor, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, readerErr)
		assert.Nil(t, output)
	})

	t.Run("should return resend cooldown active before the cooldown passes", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(coolingDownVerification, nil)

		output, err := NewResendEmailVerification(transactor, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, domain.ErrEmailVerificationResendCooldownActive)
		assert.Nil(t, output)
	})

	t.Run("should return resend cooldown active when a concurrent resend updated first", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(domain.RehydrateEmailVerification(cooledDownVerificationParams), nil)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		verificationCodeIssuer.EXPECT().Generate().Return(verificationCode)
		verificationCodeIssuer.EXPECT().Hash("012345").Return("hashed-code")
		emailVerificationRepo.EXPECT().UpdateEmailVerificationCodeByUserID(mock.Anything, mock.Anything).Return(domain.ErrEmailVerificationResendCooldownActive)

		output, err := NewResendEmailVerification(transactor, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, domain.ErrEmailVerificationResendCooldownActive)
		assert.Nil(t, output)
	})

	t.Run("should return email verification repo error", func(t *testing.T) {
		repoErr := errors.New("repo failed")
		transactor := NewMockTransactor(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(domain.RehydrateEmailVerification(cooledDownVerificationParams), nil)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		verificationCodeIssuer.EXPECT().Generate().Return(verificationCode)
		verificationCodeIssuer.EXPECT().Hash("012345").Return("hashed-code")
		emailVerificationRepo.EXPECT().UpdateEmailVerificationCodeByUserID(mock.Anything, mock.Anything).Return(repoErr)

		output, err := NewResendEmailVerification(transactor, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, repoErr)
		assert.Nil(t, output)
	})

	t.Run("should return emailer error so the update rolls back", func(t *testing.T) {
		sendErr := errors.New("send failed")
		transactor := NewMockTransactor(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(domain.RehydrateEmailVerification(cooledDownVerificationParams), nil)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		verificationCodeIssuer.EXPECT().Generate().Return(verificationCode)
		verificationCodeIssuer.EXPECT().Hash("012345").Return("hashed-code")
		emailVerificationRepo.EXPECT().UpdateEmailVerificationCodeByUserID(mock.Anything, mock.Anything).Return(nil)
		emailer.EXPECT().Send(mock.Anything, email, emailVerificationTemplate, mock.Anything).Return(sendErr)

		output, err := NewResendEmailVerification(transactor, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, sendErr)
		assert.Nil(t, output)
	})
}
