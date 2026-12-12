package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/nazariyholovach/mellow/apps/api/cfg/env"
	"github.com/nazariyholovach/mellow/apps/api/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := env.Load()
	if err != nil {
		log.Fatal(err)
	}

	app, err := app.New(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		_ = app.Close()
	}()

	if err := app.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
