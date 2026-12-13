package scalars

import (
	"fmt"

	"github.com/99designs/gqlgen/graphql"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

func MarshalURL(url kernel.URL) graphql.Marshaler {
	return graphql.MarshalString(url.String())
}

func UnmarshalURL(val any) (kernel.URL, error) {
	raw, ok := val.(string)
	if !ok {
		return kernel.URL{}, fmt.Errorf("url must be a string")
	}

	url, err := kernel.NewURL(raw)
	if err != nil {
		return kernel.URL{}, err
	}

	return url, nil
}
