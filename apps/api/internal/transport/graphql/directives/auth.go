package directives

import (
	"context"
	"errors"

	"github.com/99designs/gqlgen/graphql"
	"github.com/nazariyholovach/mellow/apps/api/internal/transport/http/middleware"
)

var ErrUnauthenticated = errors.New("unauthenticated")

func Auth(ctx context.Context, obj any, next graphql.Resolver) (any, error) {
	if _, ok := middleware.LookupUserID(ctx); !ok {
		return nil, ErrUnauthenticated
	}

	return next(ctx)
}
