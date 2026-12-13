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
	accessIssuer  *token.AccessIssuer
	refreshIssuer *token.RefreshIssuer
	hasher        *password.Hasher
	database      *db.Database
}

func newDependencies(ctx context.Context, cfg env.Config) (*dependencies, error) {
	accessIssuer, err := token.NewAccessIssuer(token.AccessConfig{
		Secret: []byte(cfg.AccessTokenSecret),
		TTL:    cfg.AccessTokenTTL,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize access token issuer: %w", err)
	}

	refreshIssuer, err := token.NewRefreshIssuer(token.RefreshConfig{
		TTL: cfg.RefreshTokenTTL,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize refresh token issuer: %w", err)
	}

	hasher := password.NewHasher()

	database, err := db.NewDatabase(ctx, db.Config{
		URL: cfg.DatabaseURL,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}

	return &dependencies{
		accessIssuer:  accessIssuer,
		refreshIssuer: refreshIssuer,
		hasher:        hasher,
		database:      database,
	}, nil
}

func (d *dependencies) Close() {
	d.database.Close()
}
