package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db/queries"
)

var ErrConnectionFailed = errors.New("database connection failed")

const rollbackTimeout = 5 * time.Second

type txKey struct{}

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

func (d *Database) Tx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}

	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rollbackTimeout)
		defer cancel()
		_ = tx.Rollback(ctx)
	}()

	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func (d *Database) Queries(ctx context.Context) *queries.Queries {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return d.queries.WithTx(tx)
	}

	return d.queries
}

func (d *Database) Close() {
	d.pool.Close()
}
