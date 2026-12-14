package auth

import (
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db/queries"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/persistence"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
)

type Dependencies struct {
	Queries       *queries.Queries
	Hasher        application.PasswordHasher
	AccessIssuer  application.AccessTokenIssuer
	RefreshIssuer application.RefreshTokenIssuer
}

type Module struct {
	Register *application.Register
	Login    *application.Login
}

func NewModule(deps Dependencies) *Module {
	userRepo := persistence.NewUserRepo(deps.Queries)
	userReader := persistence.NewUserReader(deps.Queries)
	authSessionRepo := persistence.NewAuthSessionRepo(deps.Queries)

	return &Module{
		Register: application.NewRegister(userRepo, deps.Hasher),
		Login:    application.NewLogin(userReader, authSessionRepo, deps.Hasher, deps.AccessIssuer, deps.RefreshIssuer),
	}
}
