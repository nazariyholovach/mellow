package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/nazariyholovach/mellow/apps/api/cfg/env"
	"github.com/nazariyholovach/mellow/apps/api/internal/infrastructure/db"
	"github.com/nazariyholovach/mellow/apps/api/internal/infrastructure/security/jwt"
	"golang.org/x/sync/errgroup"
)

type App struct {
	srv *http.Server
	cfg env.Config
	db  *sql.DB
}

func New(ctx context.Context, cfg env.Config) (*App, error) {
	_, err := jwt.New(jwt.Config{
		Secret: []byte(cfg.JWTSecret),
		TTL:    cfg.AccessTokenTTL,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize JWT service: %w", err)
	}

	database, err := db.New(ctx, db.Config{
		Host:     cfg.MySQLHost,
		Port:     cfg.MySQLPort,
		Database: cfg.MySQLDatabase,
		User:     cfg.MySQLUser,
		Password: cfg.MySQLPassword,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	srv := http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: mux,
	}

	return &App{
		srv: &srv,
		cfg: cfg,
		db:  database,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	if a.cfg.AppEnv == "development" {
		log.Printf("🚀 API running at http://localhost%s", a.srv.Addr)
	}

	group, ctx := errgroup.WithContext(ctx)

	group.Go(func() error {
		if err := a.srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			return err
		}

		return nil
	})

	group.Go(func() error {
		<-ctx.Done()

		// Give in-flight requests time to finish before shutting down.
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		return a.srv.Shutdown(shutdownCtx)
	})

	return group.Wait()
}

func (a *App) Close() error {
	return a.db.Close()
}
