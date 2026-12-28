package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

var (
	ErrUnknownOAuthProvider  = errors.New("unknown oauth provider")
	ErrOAuthEmailNotVerified = errors.New("oauth email not verified")
	ErrInvalidOAuthState     = errors.New("invalid oauth state")
)

type LoginWithOAuthInput struct {
	Provider domain.OAuthProviderName
	Code     string
	Verifier string
}

type LoginWithOAuthOutput struct {
	AccessToken           string
	RefreshToken          string
	RefreshTokenExpiresAt kernel.Timestamp
}

type LoginWithOAuth struct {
	transactor            Transactor
	userReader            UserReader
	userRepo              UserRepo
	oauthAccountReader    OAuthAccountReader
	oauthAccountRepo      OAuthAccountRepo
	authSessionRepo       AuthSessionRepo
	emailVerificationRepo EmailVerificationRepo
	providers             map[domain.OAuthProviderName]OAuthProvider
	accessIssuer          AccessTokenIssuer
	refreshIssuer         RefreshTokenIssuer
}

func NewLoginWithOAuth(transactor Transactor, userReader UserReader, userRepo UserRepo, oauthAccountReader OAuthAccountReader, oauthAccountRepo OAuthAccountRepo, authSessionRepo AuthSessionRepo, emailVerificationRepo EmailVerificationRepo, providers map[domain.OAuthProviderName]OAuthProvider, accessIssuer AccessTokenIssuer, refreshIssuer RefreshTokenIssuer) *LoginWithOAuth {
	return &LoginWithOAuth{
		transactor:            transactor,
		userReader:            userReader,
		userRepo:              userRepo,
		oauthAccountReader:    oauthAccountReader,
		oauthAccountRepo:      oauthAccountRepo,
		authSessionRepo:       authSessionRepo,
		emailVerificationRepo: emailVerificationRepo,
		providers:             providers,
		accessIssuer:          accessIssuer,
		refreshIssuer:         refreshIssuer,
	}
}

func (l *LoginWithOAuth) Execute(ctx context.Context, input LoginWithOAuthInput) (*LoginWithOAuthOutput, error) {
	provider, ok := l.providers[input.Provider]
	if !ok {
		return nil, ErrUnknownOAuthProvider
	}

	oauthUser, err := provider.GetUser(ctx, input.Code, input.Verifier)
	if err != nil {
		return nil, fmt.Errorf("get oauth user: %w", err)
	}
	if !oauthUser.EmailVerified {
		return nil, ErrOAuthEmailNotVerified
	}

	userID, err := l.oauthAccountReader.GetUserIDByOAuthAccount(ctx, input.Provider, oauthUser.ProviderUserID)
	if err != nil && !errors.Is(err, domain.ErrOAuthAccountNotFound) {
		return nil, fmt.Errorf("get user id by oauth account: %w", err)
	}

	if errors.Is(err, domain.ErrOAuthAccountNotFound) {
		err = l.transactor.Tx(ctx, func(ctx context.Context) error {
			user, err := l.userReader.GetUserByEmail(ctx, oauthUser.Email)

			switch {
			case errors.Is(err, domain.ErrUserNotFound):
				userID, err = l.userRepo.CreateVerifiedUser(ctx, oauthUser.Email)
				if err != nil {
					return fmt.Errorf("create verified user: %w", err)
				}

			case err != nil:
				return fmt.Errorf("get user by email: %w", err)

			case user.EmailVerifiedAt() != nil:
				userID = user.ID()

			default:
				userID = user.ID()

				// Nobody proved they own this email, so the old password and sessions may belong to a stranger.
				if err := l.userRepo.VerifyUserEmailAndClearPassword(ctx, userID); err != nil {
					return fmt.Errorf("verify user email and clear password: %w", err)
				}
				if err := l.authSessionRepo.RevokeAuthSessionsByUserID(ctx, userID); err != nil {
					return fmt.Errorf("revoke auth sessions by user id: %w", err)
				}
				if err := l.emailVerificationRepo.DeleteEmailVerificationByUserID(ctx, userID); err != nil {
					return fmt.Errorf("delete email verification by user id: %w", err)
				}
			}

			err = l.oauthAccountRepo.CreateOAuthAccount(ctx, CreateOAuthAccountData{
				UserID:         userID,
				Provider:       input.Provider,
				ProviderUserID: oauthUser.ProviderUserID,
			})
			if err != nil {
				return fmt.Errorf("create oauth account: %w", err)
			}

			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	accessToken, err := l.accessIssuer.Generate(userID)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	refreshToken := l.refreshIssuer.Generate()

	err = l.authSessionRepo.CreateAuthSession(ctx, CreateAuthSessionData{
		UserID:           userID,
		RefreshTokenHash: l.refreshIssuer.Hash(refreshToken.Value),
		ExpiresAt:        refreshToken.ExpiresAt,
	})
	if err != nil {
		return nil, fmt.Errorf("create auth session: %w", err)
	}

	return &LoginWithOAuthOutput{
		AccessToken:           accessToken.Value,
		RefreshToken:          refreshToken.Value,
		RefreshTokenExpiresAt: refreshToken.ExpiresAt,
	}, nil
}
