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
	VerificationCodeIssuer application.VerificationCodeIssuer
	Emailer                application.Emailer
}

type Module struct {
	Register             *application.Register
	Login                *application.Login
	Refresh              *application.Refresh
	Logout               *application.Logout
	VerifyEmail          *application.VerifyEmail
	GetEmailVerification *application.GetEmailVerification
}

func NewModule(deps Dependencies) *Module {
	userReader := persistence.NewUserReader(deps.Database)
	userRepo := persistence.NewUserRepo(deps.Database)
	emailVerificationRepo := persistence.NewEmailVerificationRepo(deps.Database)
	emailVerificationReader := persistence.NewEmailVerificationReader(deps.Database)
	authSessionReader := persistence.NewAuthSessionReader(deps.Database)
	authSessionRepo := persistence.NewAuthSessionRepo(deps.Database)

	return &Module{
		Register:             application.NewRegister(deps.Database, userRepo, emailVerificationRepo, deps.Hasher, deps.VerificationCodeIssuer, deps.Emailer),
		Login:                application.NewLogin(userReader, authSessionRepo, deps.Hasher, deps.AccessIssuer, deps.RefreshIssuer),
		Refresh:              application.NewRefresh(authSessionReader, authSessionRepo, deps.AccessIssuer, deps.RefreshIssuer),
		Logout:               application.NewLogout(authSessionRepo, deps.RefreshIssuer),
		VerifyEmail:          application.NewVerifyEmail(deps.Database, userRepo, emailVerificationRepo, deps.VerificationCodeIssuer),
		GetEmailVerification: application.NewGetEmailVerification(emailVerificationReader),
	}
}
