package auth

import (
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/persistence"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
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
	Refresh                 *application.Refresh
	Logout                  *application.Logout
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

	return &Module{
		Register:                application.NewRegister(deps.Database, userRepo, authSessionRepo, emailVerificationRepo, deps.Hasher, deps.AccessIssuer, deps.RefreshIssuer, deps.VerificationCodeIssuer, deps.Emailer),
		Login:                   application.NewLogin(userReader, authSessionRepo, deps.Hasher, deps.AccessIssuer, deps.RefreshIssuer),
		Refresh:                 application.NewRefresh(authSessionReader, authSessionRepo, deps.AccessIssuer, deps.RefreshIssuer),
		Logout:                  application.NewLogout(authSessionRepo, deps.RefreshIssuer),
		GetUser:                 application.NewGetUser(userReader),
		GetEmailVerification:    application.NewGetEmailVerification(emailVerificationReader),
		VerifyEmail:             application.NewVerifyEmail(deps.Database, userRepo, emailVerificationRepo, deps.VerificationCodeIssuer),
		ResendEmailVerification: application.NewResendEmailVerification(deps.Database, emailVerificationReader, emailVerificationRepo, deps.VerificationCodeIssuer, deps.Emailer),
	}
}
