package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db/queries"
)

var ErrConnectionFailed = errors.New("database connection failed")

type Config struct {
	URL string
}

type Database struct {
	pool    *pgxpool.Pool
	queries *queries.Queries
}

func NewDatabase(ctx context.Context, cfg Config) (*Database, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}

	// Limit the size and lifetime of pooled connections.
	poolCfg.MaxConns = 10
	poolCfg.MaxConnLifetime = 3 * time.Minute
	poolCfg.MaxConnIdleTime = time.Minute

	// Create a database connection pool.
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}

	// Set a timeout for the database connection check.
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Verify that the database is reachable.
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()

		return nil, fmt.Errorf("%w: %w", ErrConnectionFailed, err)
	}

	return &Database{
		pool:    pool,
		queries: queries.New(pool),
	}, nil
}

func (d *Database) Queries() *queries.Queries {
	return d.queries
}

func (d *Database) Close() {
	d.pool.Close()
}
