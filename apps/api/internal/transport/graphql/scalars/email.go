package scalars

import (
	"fmt"

	"github.com/99designs/gqlgen/graphql"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

func MarshalEmail(email kernel.Email) graphql.Marshaler {
	return graphql.MarshalString(email.String())
}

func UnmarshalEmail(val any) (kernel.Email, error) {
	raw, ok := val.(string)
	if !ok {
		return kernel.Email{}, fmt.Errorf("email must be a string")
	}

	email, err := kernel.NewEmail(raw)
	if err != nil {
		return kernel.Email{}, err
	}

	return email, nil
}
