package resolvers

import (
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth"
)

type Resolver struct {
	auth *auth.Module
}

func NewResolver(auth *auth.Module) *Resolver {
	return &Resolver{
		auth: auth,
	}
}
