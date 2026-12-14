package scalars

import (
	"fmt"

	"github.com/99designs/gqlgen/graphql"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

func MarshalUUID(uuid kernel.UUID) graphql.Marshaler {
	return graphql.MarshalString(uuid.String())
}

func UnmarshalUUID(val any) (kernel.UUID, error) {
	raw, ok := val.(string)
	if !ok {
		return kernel.UUID{}, fmt.Errorf("uuid must be a string")
	}

	uuid, err := kernel.ParseUUID(raw)
	if err != nil {
		return kernel.UUID{}, err
	}

	return uuid, nil
}
