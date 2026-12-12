package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/nazariyholovach/mellow/apps/api/cfg/env"
	"golang.org/x/sync/errgroup"
)

type App struct {
	srv  *http.Server
	cfg  env.Config
	deps *dependencies
}

func New(ctx context.Context, cfg env.Config) (*App, error) {
	deps, err := newDependencies(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("initialize dependencies: %w", err)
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
		srv:  &srv,
		cfg:  cfg,
		deps: deps,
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
	a.deps.Close()

	return nil
}
