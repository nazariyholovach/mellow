package scalars

import (
	"fmt"

	"github.com/99designs/gqlgen/graphql"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

func MarshalTimestamp(timestamp kernel.Timestamp) graphql.Marshaler {
	return graphql.MarshalString(timestamp.String())
}

func UnmarshalTimestamp(val any) (kernel.Timestamp, error) {
	raw, ok := val.(string)
	if !ok {
		return kernel.Timestamp{}, fmt.Errorf("timestamp must be a string")
	}

	timestamp, err := kernel.ParseTimestamp(raw)
	if err != nil {
		return kernel.Timestamp{}, err
	}

	return timestamp, nil
}
