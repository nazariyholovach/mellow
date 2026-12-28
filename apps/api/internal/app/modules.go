package app

import (
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth"
)

type modules struct {
	auth *auth.Module
}

func newModule(deps *dependencies) *modules {
	return &modules{
		auth: auth.NewModule(auth.Dependencies{
			Database:               deps.database,
			Hasher:                 deps.hasher,
			AccessIssuer:           deps.accessIssuer,
			RefreshIssuer:          deps.refreshIssuer,
			VerificationCodeIssuer: deps.verificationCodeIssuer,
			GoogleProvider:         deps.googleProvider,
			Emailer:                deps.emailer,
		}),
	}
}
