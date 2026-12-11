package app

import (
	"fmt"
	"log"
	"net/http"

	"github.com/nazariyholovach/mellow/apps/api/cfg/env"
	"github.com/nazariyholovach/mellow/apps/api/internal/infrastructure/security/jwt"
)

type App struct {
	srv *http.Server
	cfg env.Config
}

func New(cfg env.Config) (*App, error) {
	_, err := jwt.New(jwt.Config{
		Secret: []byte(cfg.JWTSecret),
		TTL:    cfg.AccessTokenTTL,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize JWT service: %w", err)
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
	}, nil
}

func (a *App) Run() error {
	if a.cfg.AppEnv == "development" {
		log.Printf("🚀 API running at http://localhost%s", a.srv.Addr)
	}

	return a.srv.ListenAndServe()
}
