package app

import (
	"fmt"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/nazariyholovach/mellow/apps/api/cfg/env"
	"github.com/nazariyholovach/mellow/apps/api/internal/transport/graphql"
	"github.com/nazariyholovach/mellow/apps/api/internal/transport/graphql/directives"
	"github.com/nazariyholovach/mellow/apps/api/internal/transport/graphql/generated"
	"github.com/nazariyholovach/mellow/apps/api/internal/transport/graphql/resolvers"
	"github.com/nazariyholovach/mellow/apps/api/internal/transport/http/middleware"
)

func newServer(cfg env.Config, deps *dependencies, modules *modules) *http.Server {
	resolver := resolvers.NewResolver(modules.auth)

	mux := http.NewServeMux()

	graphqlSrv := handler.New(generated.NewExecutableSchema(generated.Config{
		Resolvers: resolver,
		Directives: generated.DirectiveRoot{
			Auth: directives.Auth,
		},
	}))
	graphqlSrv.AddTransport(transport.POST{})
	graphqlSrv.SetErrorPresenter(graphql.PresentError)

	if cfg.AppEnv == "development" {
		graphqlSrv.Use(extension.Introspection{})
		mux.Handle("GET /playground", playground.Handler("Mellow", "/graphql"))
	}

	mux.Handle("POST /graphql", middleware.Chain(
		graphqlSrv,
		middleware.WithRequest,
		middleware.WithResponseWriter,
		middleware.WithAuth(deps.accessIssuer),
	))

	return &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: mux,
	}
}
