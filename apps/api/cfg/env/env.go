package env

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	// ─────────────────────────────────────
	// Application
	// ─────────────────────────────────────

	AppEnv string `env:"APP_ENV" envDefault:"development"`

	// ─────────────────────────────────────
	// API
	// ─────────────────────────────────────

	Port int `env:"API_PORT" envDefault:"8080"`

	// ─────────────────────────────────────
	// Database
	// ─────────────────────────────────────

	MySQLHost     string `env:"MYSQL_HOST" envDefault:"localhost"`
	MySQLPort     int    `env:"MYSQL_PORT" envDefault:"3306"`
	MySQLDatabase string `env:"MYSQL_DATABASE,required,notEmpty"`
	MySQLUser     string `env:"MYSQL_USER,required,notEmpty"`
	MySQLPassword string `env:"MYSQL_PASSWORD,required,notEmpty"`

	// ─────────────────────────────────────
	// JWT Authentication
	// ─────────────────────────────────────

	JWTSecret       string        `env:"JWT_SECRET,required,notEmpty"`
	AccessTokenTTL  time.Duration `env:"ACCESS_TOKEN_TTL" envDefault:"15m"`
	RefreshTokenTTL time.Duration `env:"REFRESH_TOKEN_TTL" envDefault:"168h"`
}

func Load() (Config, error) {
	cfg, err := env.ParseAs[Config]()

	if err != nil {
		return Config{}, fmt.Errorf("load environment configuration: %w", err)
	}

	return cfg, err
}
