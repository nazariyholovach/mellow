package app

import (
	"context"
	"fmt"

	"github.com/nazariyholovach/mellow/apps/api/cfg/env"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/security/password"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/security/token"
)

type dependencies struct {
	token    *token.Issuer
	hasher   *password.Hasher
	database *db.Database
}

func newDependencies(ctx context.Context, cfg env.Config) (*dependencies, error) {
	issuer, err := token.NewIssuer(token.Config{
		Secret: []byte(cfg.AccessTokenSecret),
		TTL:    cfg.AccessTokenTTL,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize token issuer: %w", err)
	}

	hasher := password.NewHasher()

	database, err := db.NewDatabase(ctx, db.Config{
		URL: cfg.DatabaseURL,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}

	return &dependencies{
		token:    issuer,
		hasher:   hasher,
		database: database,
	}, nil
}

func (d *dependencies) Close() {
	d.database.Close()
}
