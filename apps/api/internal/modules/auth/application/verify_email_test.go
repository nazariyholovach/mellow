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

func TestVerifyEmail(t *testing.T) {
	input := VerifyEmailInput{
		UserID: kernel.NewUUID(uuid.New()),
		Code:   "012345",
	}

	emailVerification := &EmailVerificationProjection{
		CodeHash:  "hashed-code",
		Attempts:  0,
		ExpiresAt: kernel.NewTimestamp(time.Now().Add(time.Hour)),
	}

	t.Run("should verify user email and delete email verification", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(emailVerification, nil)
		verificationCodeIssuer.EXPECT().Compare("012345", "hashed-code").Return(true)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		userRepo.EXPECT().VerifyUserEmail(mock.Anything, input.UserID).Return(nil)
		emailVerificationRepo.EXPECT().DeleteEmailVerificationByUserID(mock.Anything, input.UserID).Return(nil)

		err := NewVerifyEmail(transactor, userRepo, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer).
			Execute(context.Background(), input)

		require.NoError(t, err)
	})

	t.Run("should return invalid verification code when email verification is not found", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(nil, domain.ErrEmailVerificationNotFound)

		err := NewVerifyEmail(transactor, userRepo, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, ErrInvalidVerificationCode)
	})

	t.Run("should return email verification reader error", func(t *testing.T) {
		readerErr := errors.New("reader failed")
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(nil, readerErr)

		err := NewVerifyEmail(transactor, userRepo, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, readerErr)
		assert.NotErrorIs(t, err, ErrInvalidVerificationCode)
	})

	t.Run("should return too many verification attempts without comparing code", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(&EmailVerificationProjection{
			CodeHash:  "hashed-code",
			Attempts:  maxEmailVerificationAttempts,
			ExpiresAt: kernel.NewTimestamp(time.Now().Add(time.Hour)),
		}, nil)

		err := NewVerifyEmail(transactor, userRepo, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, ErrTooManyVerificationAttempts)
	})

	t.Run("should return verification code expired without comparing code", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(&EmailVerificationProjection{
			CodeHash:  "hashed-code",
			Attempts:  0,
			ExpiresAt: kernel.NewTimestamp(time.Now().Add(-time.Minute)),
		}, nil)

		err := NewVerifyEmail(transactor, userRepo, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, ErrVerificationCodeExpired)
	})

	t.Run("should increment attempts and return invalid verification code for wrong code", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(emailVerification, nil)
		verificationCodeIssuer.EXPECT().Compare("012345", "hashed-code").Return(false)
		emailVerificationRepo.EXPECT().IncrementEmailVerificationAttemptsByUserID(mock.Anything, input.UserID).Return(nil)

		err := NewVerifyEmail(transactor, userRepo, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, ErrInvalidVerificationCode)
	})

	t.Run("should return increment attempts error for wrong code", func(t *testing.T) {
		repoErr := errors.New("increment failed")
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(emailVerification, nil)
		verificationCodeIssuer.EXPECT().Compare("012345", "hashed-code").Return(false)
		emailVerificationRepo.EXPECT().IncrementEmailVerificationAttemptsByUserID(mock.Anything, input.UserID).Return(repoErr)

		err := NewVerifyEmail(transactor, userRepo, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, repoErr)
		assert.NotErrorIs(t, err, ErrInvalidVerificationCode)
	})

	t.Run("should return invalid verification code without deleting when user is not found", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(emailVerification, nil)
		verificationCodeIssuer.EXPECT().Compare("012345", "hashed-code").Return(true)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		userRepo.EXPECT().VerifyUserEmail(mock.Anything, input.UserID).Return(domain.ErrUserNotFound)

		err := NewVerifyEmail(transactor, userRepo, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, ErrInvalidVerificationCode)
	})

	t.Run("should return verify user email error without deleting", func(t *testing.T) {
		repoErr := errors.New("verify failed")
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(emailVerification, nil)
		verificationCodeIssuer.EXPECT().Compare("012345", "hashed-code").Return(true)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		userRepo.EXPECT().VerifyUserEmail(mock.Anything, input.UserID).Return(repoErr)

		err := NewVerifyEmail(transactor, userRepo, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, repoErr)
		assert.NotErrorIs(t, err, ErrInvalidVerificationCode)
	})

	t.Run("should return delete email verification error", func(t *testing.T) {
		repoErr := errors.New("delete failed")
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(emailVerification, nil)
		verificationCodeIssuer.EXPECT().Compare("012345", "hashed-code").Return(true)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		userRepo.EXPECT().VerifyUserEmail(mock.Anything, input.UserID).Return(nil)
		emailVerificationRepo.EXPECT().DeleteEmailVerificationByUserID(mock.Anything, input.UserID).Return(repoErr)

		err := NewVerifyEmail(transactor, userRepo, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("should return transaction error", func(t *testing.T) {
		txErr := errors.New("begin failed")
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		emailVerificationReader := NewMockEmailVerificationReader(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)

		emailVerificationReader.EXPECT().GetEmailVerificationByUserID(mock.Anything, input.UserID).Return(emailVerification, nil)
		verificationCodeIssuer.EXPECT().Compare("012345", "hashed-code").Return(true)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).Return(txErr)

		err := NewVerifyEmail(transactor, userRepo, emailVerificationReader, emailVerificationRepo, verificationCodeIssuer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, txErr)
	})
}
