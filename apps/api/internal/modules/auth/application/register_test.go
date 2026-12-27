package application

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestRegister(t *testing.T) {
	email, err := kernel.NewEmail("user@example.com")
	require.NoError(t, err)

	input := RegisterInput{
		Email:    email,
		Password: "correct-horse-battery-staple",
	}

	createUserData := CreateUserData{
		Email:        email,
		PasswordHash: "hashed-password",
	}

	now := kernel.NewTimestamp(time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC))
	user := domain.RehydrateUser(domain.RehydrateUserParams{
		ID:        kernel.NewUUID(uuid.New()),
		Email:     email,
		CreatedAt: now,
		UpdatedAt: now,
	})

	verificationCode := IssuedVerificationCode{
		Value:     "012345",
		ExpiresAt: kernel.NewTimestamp(time.Date(2026, 12, 16, 12, 15, 0, 0, time.UTC)),
	}

	accessToken := IssuedAccessToken{
		Value:     "access-token",
		ExpiresAt: kernel.NewTimestamp(time.Date(2026, 12, 16, 12, 15, 0, 0, time.UTC)),
	}

	refreshToken := IssuedRefreshToken{
		Value:     "refresh-token",
		ExpiresAt: kernel.NewTimestamp(time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)),
	}

	createAuthSessionData := CreateAuthSessionData{
		UserID:           user.ID(),
		RefreshTokenHash: "hashed-refresh-token",
		ExpiresAt:        refreshToken.ExpiresAt,
	}

	createEmailVerificationData := CreateEmailVerificationData{
		UserID:    user.ID(),
		CodeHash:  "hashed-code",
		ExpiresAt: verificationCode.ExpiresAt,
	}

	t.Run("should create user, auth session and email verification, then send the code", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		hasher.EXPECT().Hash("correct-horse-battery-staple").Return("hashed-password", nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		verificationCodeIssuer.EXPECT().Generate().Return(verificationCode)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		userRepo.EXPECT().CreateUser(mock.Anything, createUserData).Return(user, nil)
		accessIssuer.EXPECT().Generate(user.ID()).Return(accessToken, nil)
		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().CreateAuthSession(mock.Anything, createAuthSessionData).Return(nil)
		verificationCodeIssuer.EXPECT().Hash("012345").Return("hashed-code")
		emailVerificationRepo.EXPECT().CreateEmailVerification(mock.Anything, createEmailVerificationData).Return(nil)
		sent := make(chan struct{})
		emailer.EXPECT().Send(mock.Anything, email, emailVerificationTemplate, struct{ Code string }{Code: "012345"}).
			Run(func(ctx context.Context, to kernel.Email, template string, data any) {
				close(sent)
			}).
			Return(nil)

		output, err := NewRegister(transactor, userRepo, authSessionRepo, emailVerificationRepo, hasher, accessIssuer, refreshIssuer, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		require.NoError(t, err)
		assert.Equal(t, &RegisterOutput{
			User:                  user,
			AccessToken:           accessToken.Value,
			AccessTokenExpiresAt:  accessToken.ExpiresAt,
			RefreshToken:          refreshToken.Value,
			RefreshTokenExpiresAt: refreshToken.ExpiresAt,
		}, output)

		select {
		case <-sent:
		case <-time.After(time.Second):
			t.Fatal("verification email was not sent")
		}
	})

	t.Run("should hash trimmed password", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		hasher.EXPECT().Hash("correct-horse-battery-staple").Return("hashed-password", nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		verificationCodeIssuer.EXPECT().Generate().Return(verificationCode)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		userRepo.EXPECT().CreateUser(mock.Anything, createUserData).Return(user, nil)
		accessIssuer.EXPECT().Generate(user.ID()).Return(accessToken, nil)
		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().CreateAuthSession(mock.Anything, createAuthSessionData).Return(nil)
		verificationCodeIssuer.EXPECT().Hash("012345").Return("hashed-code")
		emailVerificationRepo.EXPECT().CreateEmailVerification(mock.Anything, createEmailVerificationData).Return(nil)
		sent := make(chan struct{})
		emailer.EXPECT().Send(mock.Anything, email, emailVerificationTemplate, mock.Anything).
			Run(func(ctx context.Context, to kernel.Email, template string, data any) {
				close(sent)
			}).
			Return(nil)

		output, err := NewRegister(transactor, userRepo, authSessionRepo, emailVerificationRepo, hasher, accessIssuer, refreshIssuer, verificationCodeIssuer, emailer).
			Execute(context.Background(), RegisterInput{
				Email:    email,
				Password: "  correct-horse-battery-staple  ",
			})

		require.NoError(t, err)
		assert.Same(t, user, output.User)

		select {
		case <-sent:
		case <-time.After(time.Second):
			t.Fatal("verification email was not sent")
		}
	})

	t.Run("should reject invalid password without hashing or creating", func(t *testing.T) {
		for _, tc := range []struct {
			password string
			err      error
		}{
			{"", domain.ErrPasswordTooShort},
			{"short", domain.ErrPasswordTooShort},
			{strings.Repeat("a", domain.MaxPasswordLength+1), domain.ErrPasswordTooLong},
			{"     hello     ", domain.ErrPasswordTooShort},
			{"пароль12345", domain.ErrPasswordInvalidCharacter},
		} {
			transactor := NewMockTransactor(t)
			userRepo := NewMockUserRepo(t)
			authSessionRepo := NewMockAuthSessionRepo(t)
			emailVerificationRepo := NewMockEmailVerificationRepo(t)
			hasher := NewMockPasswordHasher(t)
			accessIssuer := NewMockAccessTokenIssuer(t)
			refreshIssuer := NewMockRefreshTokenIssuer(t)
			verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
			emailer := NewMockEmailer(t)

			output, err := NewRegister(transactor, userRepo, authSessionRepo, emailVerificationRepo, hasher, accessIssuer, refreshIssuer, verificationCodeIssuer, emailer).
				Execute(context.Background(), RegisterInput{
					Email:    email,
					Password: tc.password,
				})

			assert.ErrorIs(t, err, tc.err, tc.password)
			assert.Nil(t, output, tc.password)
		}
	})

	t.Run("should return hasher error without creating", func(t *testing.T) {
		hashErr := errors.New("hash failed")
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		hasher.EXPECT().Hash(mock.Anything).Return("", hashErr)

		output, err := NewRegister(transactor, userRepo, authSessionRepo, emailVerificationRepo, hasher, accessIssuer, refreshIssuer, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, hashErr)
		assert.Nil(t, output)
	})

	t.Run("should return transaction error without sending", func(t *testing.T) {
		txErr := errors.New("begin transaction failed")
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		hasher.EXPECT().Hash(mock.Anything).Return("hashed-password", nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		verificationCodeIssuer.EXPECT().Generate().Return(verificationCode)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).Return(txErr)

		output, err := NewRegister(transactor, userRepo, authSessionRepo, emailVerificationRepo, hasher, accessIssuer, refreshIssuer, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, txErr)
		assert.Nil(t, output)
	})

	t.Run("should return user already exists error without creating auth session or verification", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		hasher.EXPECT().Hash(mock.Anything).Return("hashed-password", nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		verificationCodeIssuer.EXPECT().Generate().Return(verificationCode)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		userRepo.EXPECT().CreateUser(mock.Anything, createUserData).Return(nil, domain.ErrUserAlreadyExists)

		output, err := NewRegister(transactor, userRepo, authSessionRepo, emailVerificationRepo, hasher, accessIssuer, refreshIssuer, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, domain.ErrUserAlreadyExists)
		assert.Nil(t, output)
	})

	t.Run("should return user repo error without creating auth session or verification", func(t *testing.T) {
		repoErr := errors.New("create user failed")
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		hasher.EXPECT().Hash(mock.Anything).Return("hashed-password", nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		verificationCodeIssuer.EXPECT().Generate().Return(verificationCode)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		userRepo.EXPECT().CreateUser(mock.Anything, createUserData).Return(nil, repoErr)

		output, err := NewRegister(transactor, userRepo, authSessionRepo, emailVerificationRepo, hasher, accessIssuer, refreshIssuer, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, repoErr)
		assert.Nil(t, output)
	})

	t.Run("should return auth session repo error without creating verification", func(t *testing.T) {
		repoErr := errors.New("create auth session failed")
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		hasher.EXPECT().Hash(mock.Anything).Return("hashed-password", nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		verificationCodeIssuer.EXPECT().Generate().Return(verificationCode)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		userRepo.EXPECT().CreateUser(mock.Anything, createUserData).Return(user, nil)
		accessIssuer.EXPECT().Generate(user.ID()).Return(accessToken, nil)
		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().CreateAuthSession(mock.Anything, createAuthSessionData).Return(repoErr)

		output, err := NewRegister(transactor, userRepo, authSessionRepo, emailVerificationRepo, hasher, accessIssuer, refreshIssuer, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, repoErr)
		assert.Nil(t, output)
	})

	t.Run("should return email verification repo error without sending", func(t *testing.T) {
		repoErr := errors.New("create email verification failed")
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		hasher.EXPECT().Hash(mock.Anything).Return("hashed-password", nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		verificationCodeIssuer.EXPECT().Generate().Return(verificationCode)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		userRepo.EXPECT().CreateUser(mock.Anything, createUserData).Return(user, nil)
		accessIssuer.EXPECT().Generate(user.ID()).Return(accessToken, nil)
		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().CreateAuthSession(mock.Anything, createAuthSessionData).Return(nil)
		verificationCodeIssuer.EXPECT().Hash("012345").Return("hashed-code")
		emailVerificationRepo.EXPECT().CreateEmailVerification(mock.Anything, createEmailVerificationData).Return(repoErr)

		output, err := NewRegister(transactor, userRepo, authSessionRepo, emailVerificationRepo, hasher, accessIssuer, refreshIssuer, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, repoErr)
		assert.Nil(t, output)
	})

	t.Run("should return access issuer error without creating auth session or verification", func(t *testing.T) {
		issuerErr := errors.New("sign failed")
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		hasher.EXPECT().Hash(mock.Anything).Return("hashed-password", nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		verificationCodeIssuer.EXPECT().Generate().Return(verificationCode)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})

		userRepo.EXPECT().CreateUser(mock.Anything, createUserData).Return(user, nil)
		accessIssuer.EXPECT().Generate(user.ID()).Return(IssuedAccessToken{}, issuerErr)

		output, err := NewRegister(transactor, userRepo, authSessionRepo, emailVerificationRepo, hasher, accessIssuer, refreshIssuer, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		assert.ErrorIs(t, err, issuerErr)
		assert.Nil(t, output)
	})

	t.Run("should still register when sending the email fails", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		userRepo := NewMockUserRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		hasher := NewMockPasswordHasher(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)
		verificationCodeIssuer := NewMockVerificationCodeIssuer(t)
		emailer := NewMockEmailer(t)

		hasher.EXPECT().Hash(mock.Anything).Return("hashed-password", nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		verificationCodeIssuer.EXPECT().Generate().Return(verificationCode)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		userRepo.EXPECT().CreateUser(mock.Anything, createUserData).Return(user, nil)
		accessIssuer.EXPECT().Generate(user.ID()).Return(accessToken, nil)
		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().CreateAuthSession(mock.Anything, createAuthSessionData).Return(nil)
		verificationCodeIssuer.EXPECT().Hash("012345").Return("hashed-code")
		emailVerificationRepo.EXPECT().CreateEmailVerification(mock.Anything, createEmailVerificationData).Return(nil)
		sent := make(chan struct{})
		emailer.EXPECT().Send(mock.Anything, email, emailVerificationTemplate, mock.Anything).
			Run(func(ctx context.Context, to kernel.Email, template string, data any) {
				close(sent)
			}).
			Return(errors.New("send failed"))

		output, err := NewRegister(transactor, userRepo, authSessionRepo, emailVerificationRepo, hasher, accessIssuer, refreshIssuer, verificationCodeIssuer, emailer).
			Execute(context.Background(), input)

		require.NoError(t, err)
		assert.Same(t, user, output.User)

		select {
		case <-sent:
		case <-time.After(time.Second):
			t.Fatal("verification email was not sent")
		}
	})
}
