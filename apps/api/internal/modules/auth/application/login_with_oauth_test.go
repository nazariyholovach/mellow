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

func TestLoginWithOAuth(t *testing.T) {
	email, err := kernel.NewEmail("user@example.com")
	require.NoError(t, err)

	input := LoginWithOAuthInput{
		Provider: domain.OAuthProviderGoogle,
		Code:     "code",
		Verifier: "verifier",
	}

	oauthUser := &OAuthUserProjection{
		ProviderUserID: "google-user-id",
		Email:          email,
		EmailVerified:  true,
	}

	userID := kernel.NewUUID(uuid.New())
	verifiedAt := kernel.NewTimestamp(time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC))

	verifiedUser := domain.RehydrateUser(domain.RehydrateUserParams{
		ID:              userID,
		Email:           email,
		EmailVerifiedAt: &verifiedAt,
	})

	unverifiedUser := domain.RehydrateUser(domain.RehydrateUserParams{
		ID:    userID,
		Email: email,
	})

	accessToken := IssuedAccessToken{
		Value: "access-token",
	}

	refreshToken := IssuedRefreshToken{
		Value:     "refresh-token",
		ExpiresAt: kernel.NewTimestamp(time.Date(2027, 1, 4, 12, 0, 0, 0, time.UTC)),
	}

	createOAuthAccountData := CreateOAuthAccountData{
		UserID:         userID,
		Provider:       domain.OAuthProviderGoogle,
		ProviderUserID: "google-user-id",
	}

	createAuthSessionData := CreateAuthSessionData{
		UserID:           userID,
		RefreshTokenHash: "hashed-refresh-token",
		ExpiresAt:        refreshToken.ExpiresAt,
	}

	expectedOutput := &LoginWithOAuthOutput{
		AccessToken:           accessToken.Value,
		RefreshToken:          refreshToken.Value,
		RefreshTokenExpiresAt: refreshToken.ExpiresAt,
	}

	t.Run("should login user with linked oauth account", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		provider := NewMockOAuthProvider(t)
		userReader := NewMockUserReader(t)
		userRepo := NewMockUserRepo(t)
		oauthAccountReader := NewMockOAuthAccountReader(t)
		oauthAccountRepo := NewMockOAuthAccountRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		provider.EXPECT().GetUser(mock.Anything, "code", "verifier").Return(oauthUser, nil)
		oauthAccountReader.EXPECT().GetUserIDByOAuthAccount(mock.Anything, domain.OAuthProviderGoogle, "google-user-id").Return(userID, nil)
		accessIssuer.EXPECT().Generate(userID).Return(accessToken, nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().CreateAuthSession(mock.Anything, createAuthSessionData).Return(nil)

		output, err := NewLoginWithOAuth(transactor, userReader, userRepo, oauthAccountReader, oauthAccountRepo, authSessionRepo, emailVerificationRepo, map[domain.OAuthProviderName]OAuthProvider{domain.OAuthProviderGoogle: provider}, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		require.NoError(t, err)
		assert.Equal(t, expectedOutput, output)
	})

	t.Run("should create verified user and link oauth account when email is new", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		provider := NewMockOAuthProvider(t)
		userReader := NewMockUserReader(t)
		userRepo := NewMockUserRepo(t)
		oauthAccountReader := NewMockOAuthAccountReader(t)
		oauthAccountRepo := NewMockOAuthAccountRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		provider.EXPECT().GetUser(mock.Anything, "code", "verifier").Return(oauthUser, nil)
		oauthAccountReader.EXPECT().GetUserIDByOAuthAccount(mock.Anything, domain.OAuthProviderGoogle, "google-user-id").Return(kernel.UUID{}, domain.ErrOAuthAccountNotFound)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		userReader.EXPECT().GetUserByEmail(mock.Anything, email).Return(nil, domain.ErrUserNotFound)
		userRepo.EXPECT().CreateVerifiedUser(mock.Anything, email).Return(userID, nil)
		oauthAccountRepo.EXPECT().CreateOAuthAccount(mock.Anything, createOAuthAccountData).Return(nil)
		accessIssuer.EXPECT().Generate(userID).Return(accessToken, nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().CreateAuthSession(mock.Anything, createAuthSessionData).Return(nil)

		output, err := NewLoginWithOAuth(transactor, userReader, userRepo, oauthAccountReader, oauthAccountRepo, authSessionRepo, emailVerificationRepo, map[domain.OAuthProviderName]OAuthProvider{domain.OAuthProviderGoogle: provider}, accessIssuer, refreshIssuer).
			Execute(context.Background(), input)

		require.NoError(t, err)
		assert.Equal(t, expectedOutput, output)
	})

	t.Run("should link oauth account to user with verified email", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		provider := NewMockOAuthProvider(t)
		userReader := NewMockUserReader(t)
		userRepo := NewMockUserRepo(t)
		oauthAccountReader := NewMockOAuthAccountReader(t)
		oauthAccountRepo := NewMockOAuthAccountRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		provider.EXPECT().GetUser(mock.Anything, "code", "verifier").Return(oauthUser, nil)
		oauthAccountReader.EXPECT().GetUserIDByOAuthAccount(mock.Anything, domain.OAuthProviderGoogle, "google-user-id").Return(kernel.UUID{}, domain.ErrOAuthAccountNotFound)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		userReader.EXPECT().GetUserByEmail(mock.Anything, email).Return(verifiedUser, nil)
		oauthAccountRepo.EXPECT().CreateOAuthAccount(mock.Anything, createOAuthAccountData).Return(nil)
		accessIssuer.EXPECT().Generate(userID).Return(accessToken, nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().CreateAuthSession(mock.Anything, createAuthSessionData).Return(nil)

		output, err := NewLoginWithOAuth(transactor, userReader, userRepo, oauthAccountReader, oauthAccountRepo, authSessionRepo, emailVerificationRepo, map[domain.OAuthProviderName]OAuthProvider{domain.OAuthProviderGoogle: provider}, accessIssuer, refreshIssuer).
			Execute(context.Background(), input)

		require.NoError(t, err)
		assert.Equal(t, expectedOutput, output)
	})

	t.Run("should clear password, revoke sessions and link oauth account to user with unverified email", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		provider := NewMockOAuthProvider(t)
		userReader := NewMockUserReader(t)
		userRepo := NewMockUserRepo(t)
		oauthAccountReader := NewMockOAuthAccountReader(t)
		oauthAccountRepo := NewMockOAuthAccountRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		provider.EXPECT().GetUser(mock.Anything, "code", "verifier").Return(oauthUser, nil)
		oauthAccountReader.EXPECT().GetUserIDByOAuthAccount(mock.Anything, domain.OAuthProviderGoogle, "google-user-id").Return(kernel.UUID{}, domain.ErrOAuthAccountNotFound)
		transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
		userReader.EXPECT().GetUserByEmail(mock.Anything, email).Return(unverifiedUser, nil)
		userRepo.EXPECT().VerifyUserEmailAndClearPassword(mock.Anything, userID).Return(nil)
		authSessionRepo.EXPECT().RevokeAuthSessionsByUserID(mock.Anything, userID).Return(nil)
		emailVerificationRepo.EXPECT().DeleteEmailVerificationByUserID(mock.Anything, userID).Return(nil)
		oauthAccountRepo.EXPECT().CreateOAuthAccount(mock.Anything, createOAuthAccountData).Return(nil)
		accessIssuer.EXPECT().Generate(userID).Return(accessToken, nil)
		refreshIssuer.EXPECT().Generate().Return(refreshToken)
		refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token")
		authSessionRepo.EXPECT().CreateAuthSession(mock.Anything, createAuthSessionData).Return(nil)

		output, err := NewLoginWithOAuth(transactor, userReader, userRepo, oauthAccountReader, oauthAccountRepo, authSessionRepo, emailVerificationRepo, map[domain.OAuthProviderName]OAuthProvider{domain.OAuthProviderGoogle: provider}, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		require.NoError(t, err)
		assert.Equal(t, expectedOutput, output)
	})

	t.Run("should reject unknown provider", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		userReader := NewMockUserReader(t)
		userRepo := NewMockUserRepo(t)
		oauthAccountReader := NewMockOAuthAccountReader(t)
		oauthAccountRepo := NewMockOAuthAccountRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		output, err := NewLoginWithOAuth(transactor, userReader, userRepo, oauthAccountReader, oauthAccountRepo, authSessionRepo, emailVerificationRepo, map[domain.OAuthProviderName]OAuthProvider{}, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, ErrUnknownOAuthProvider)
		assert.Nil(t, output)
	})

	t.Run("should reject unverified oauth email without reading or changing data", func(t *testing.T) {
		transactor := NewMockTransactor(t)
		provider := NewMockOAuthProvider(t)
		userReader := NewMockUserReader(t)
		userRepo := NewMockUserRepo(t)
		oauthAccountReader := NewMockOAuthAccountReader(t)
		oauthAccountRepo := NewMockOAuthAccountRepo(t)
		authSessionRepo := NewMockAuthSessionRepo(t)
		emailVerificationRepo := NewMockEmailVerificationRepo(t)
		accessIssuer := NewMockAccessTokenIssuer(t)
		refreshIssuer := NewMockRefreshTokenIssuer(t)

		provider.EXPECT().GetUser(mock.Anything, "code", "verifier").Return(&OAuthUserProjection{
			ProviderUserID: "google-user-id",
			Email:          email,
			EmailVerified:  false,
		}, nil)

		output, err := NewLoginWithOAuth(transactor, userReader, userRepo, oauthAccountReader, oauthAccountRepo, authSessionRepo, emailVerificationRepo, map[domain.OAuthProviderName]OAuthProvider{domain.OAuthProviderGoogle: provider}, accessIssuer, refreshIssuer).Execute(context.Background(), input)

		assert.ErrorIs(t, err, ErrOAuthEmailNotVerified)
		assert.Nil(t, output)
	})

	t.Run("should return error of any failed step without creating auth session", func(t *testing.T) {
		for _, tc := range []struct {
			step string
			user *domain.User
		}{
			{"get oauth user", unverifiedUser},
			{"get user id by oauth account", unverifiedUser},
			{"transaction", unverifiedUser},
			{"get user by email", unverifiedUser},
			{"create verified user", nil},
			{"verify user email and clear password", unverifiedUser},
			{"revoke auth sessions by user id", unverifiedUser},
			{"delete email verification by user id", unverifiedUser},
			{"create oauth account", unverifiedUser},
			{"generate access token", unverifiedUser},
			{"create auth session", unverifiedUser},
		} {
			stepErr := errors.New(tc.step + " failed")
			errs := map[string]error{
				"get user id by oauth account": domain.ErrOAuthAccountNotFound,
			}
			if tc.user == nil {
				errs["get user by email"] = domain.ErrUserNotFound
			}
			errs[tc.step] = stepErr

			transactor := NewMockTransactor(t)
			provider := NewMockOAuthProvider(t)
			userReader := NewMockUserReader(t)
			userRepo := NewMockUserRepo(t)
			oauthAccountReader := NewMockOAuthAccountReader(t)
			oauthAccountRepo := NewMockOAuthAccountRepo(t)
			authSessionRepo := NewMockAuthSessionRepo(t)
			emailVerificationRepo := NewMockEmailVerificationRepo(t)
			accessIssuer := NewMockAccessTokenIssuer(t)
			refreshIssuer := NewMockRefreshTokenIssuer(t)

			provider.EXPECT().GetUser(mock.Anything, "code", "verifier").Return(oauthUser, errs["get oauth user"])
			oauthAccountReader.EXPECT().GetUserIDByOAuthAccount(mock.Anything, domain.OAuthProviderGoogle, "google-user-id").Return(kernel.UUID{}, errs["get user id by oauth account"]).Maybe()
			transactor.EXPECT().Tx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
				if err := fn(ctx); err != nil {
					return err
				}
				return errs["transaction"]
			}).Maybe()
			userReader.EXPECT().GetUserByEmail(mock.Anything, email).Return(tc.user, errs["get user by email"]).Maybe()
			userRepo.EXPECT().CreateVerifiedUser(mock.Anything, email).Return(userID, errs["create verified user"]).Maybe()
			userRepo.EXPECT().VerifyUserEmailAndClearPassword(mock.Anything, userID).Return(errs["verify user email and clear password"]).Maybe()
			authSessionRepo.EXPECT().RevokeAuthSessionsByUserID(mock.Anything, userID).Return(errs["revoke auth sessions by user id"]).Maybe()
			emailVerificationRepo.EXPECT().DeleteEmailVerificationByUserID(mock.Anything, userID).Return(errs["delete email verification by user id"]).Maybe()
			oauthAccountRepo.EXPECT().CreateOAuthAccount(mock.Anything, createOAuthAccountData).Return(errs["create oauth account"]).Maybe()
			accessIssuer.EXPECT().Generate(userID).Return(accessToken, errs["generate access token"]).Maybe()
			refreshIssuer.EXPECT().Generate().Return(refreshToken).Maybe()
			refreshIssuer.EXPECT().Hash("refresh-token").Return("hashed-refresh-token").Maybe()
			if tc.step == "create auth session" {
				authSessionRepo.EXPECT().CreateAuthSession(mock.Anything, createAuthSessionData).Return(stepErr)
			}

			output, err := NewLoginWithOAuth(transactor, userReader, userRepo, oauthAccountReader, oauthAccountRepo, authSessionRepo, emailVerificationRepo, map[domain.OAuthProviderName]OAuthProvider{domain.OAuthProviderGoogle: provider}, accessIssuer, refreshIssuer).Execute(context.Background(), input)

			assert.ErrorIs(t, err, stepErr, tc.step)
			assert.Nil(t, output, tc.step)
		}
	})
}
