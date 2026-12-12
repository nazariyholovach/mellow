package auth

import (
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db/queries"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/persistence"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
)

type Dependencies struct {
	Queries  *queries.Queries
	Password application.PasswordHasher
}

type Module struct {
	Register *application.Register
}

func NewModule(deps Dependencies) *Module {
	userStore := persistence.NewUserStore(deps.Queries)

	return &Module{
		Register: application.NewRegister(userStore, deps.Password),
	}
}
