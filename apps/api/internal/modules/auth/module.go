package auth

import (
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/persistence"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
)

type Dependencies struct {
	Database               *db.Database
	Hasher                 application.PasswordHasher
	AccessIssuer           application.AccessTokenIssuer
	RefreshIssuer          application.RefreshTokenIssuer
	GoogleProvider         application.OAuthProvider
	VerificationCodeIssuer application.VerificationCodeIssuer
	Emailer                application.Emailer
}

type Module struct {
	Register                *application.Register
	Login                   *application.Login
	CreateOAuthURL          *application.CreateOAuthURL
	LoginWithOAuth          *application.LoginWithOAuth
	Logout                  *application.Logout
	Refresh                 *application.Refresh
	GetUser                 *application.GetUser
	GetEmailVerification    *application.GetEmailVerification
	VerifyEmail             *application.VerifyEmail
	ResendEmailVerification *application.ResendEmailVerification
}

func NewModule(deps Dependencies) *Module {
	userReader := persistence.NewUserReader(deps.Database)
	userRepo := persistence.NewUserRepo(deps.Database)
	emailVerificationRepo := persistence.NewEmailVerificationRepo(deps.Database)
	emailVerificationReader := persistence.NewEmailVerificationReader(deps.Database)
	authSessionReader := persistence.NewAuthSessionReader(deps.Database)
	authSessionRepo := persistence.NewAuthSessionRepo(deps.Database)
	oauthAccountReader := persistence.NewOAuthAccountReader(deps.Database)
	oauthAccountRepo := persistence.NewOAuthAccountRepo(deps.Database)

	oauthProviders := map[domain.OAuthProviderName]application.OAuthProvider{
		domain.OAuthProviderGoogle: deps.GoogleProvider,
	}

	return &Module{
		Register:                application.NewRegister(deps.Database, userRepo, authSessionRepo, emailVerificationRepo, deps.Hasher, deps.AccessIssuer, deps.RefreshIssuer, deps.VerificationCodeIssuer, deps.Emailer),
		Login:                   application.NewLogin(userReader, authSessionRepo, deps.Hasher, deps.AccessIssuer, deps.RefreshIssuer),
		CreateOAuthURL:          application.NewCreateOAuthURL(oauthProviders),
		LoginWithOAuth:          application.NewLoginWithOAuth(deps.Database, userReader, userRepo, oauthAccountReader, oauthAccountRepo, authSessionRepo, emailVerificationRepo, oauthProviders, deps.AccessIssuer, deps.RefreshIssuer),
		Logout:                  application.NewLogout(authSessionRepo, deps.RefreshIssuer),
		Refresh:                 application.NewRefresh(authSessionReader, authSessionRepo, deps.AccessIssuer, deps.RefreshIssuer),
		GetUser:                 application.NewGetUser(userReader),
		GetEmailVerification:    application.NewGetEmailVerification(emailVerificationReader),
		VerifyEmail:             application.NewVerifyEmail(deps.Database, userRepo, emailVerificationRepo, deps.VerificationCodeIssuer),
		ResendEmailVerification: application.NewResendEmailVerification(deps.Database, emailVerificationReader, emailVerificationRepo, deps.VerificationCodeIssuer, deps.Emailer),
	}
}
