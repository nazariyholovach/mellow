package env

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	// ─────────────────────────────────────
	// Application
	// ─────────────────────────────────────

	AppEnv string `env:"APP_ENV" envDefault:"development"`

	// ─────────────────────────────────────
	// HTTP Server
	// ─────────────────────────────────────

	Port int `env:"API_PORT" envDefault:"8080"`
}

func Load() (Config, error) {
	cfg, err := env.ParseAs[Config]()

	if err != nil {
		return Config{}, fmt.Errorf("load environment configuration: %w", err)
	}

	return cfg, err
}
