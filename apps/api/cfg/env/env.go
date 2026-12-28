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

	DatabaseURL string `env:"DATABASE_URL,required,notEmpty"`

	// ─────────────────────────────────────
	// Email
	// ─────────────────────────────────────

	ResendAPIKey string `env:"RESEND_API_KEY,required,notEmpty"`
	EmailFrom    string `env:"EMAIL_FROM,required,notEmpty"`

	// ─────────────────────────────────────
	// Authentication
	// ─────────────────────────────────────

	AccessTokenSecret string        `env:"ACCESS_TOKEN_SECRET,required,notEmpty"`
	AccessTokenTTL    time.Duration `env:"ACCESS_TOKEN_TTL" envDefault:"15m"`
	RefreshTokenTTL   time.Duration `env:"REFRESH_TOKEN_TTL" envDefault:"168h"`

	// ─────────────────────────────────────
	// Email Verification
	// ─────────────────────────────────────

	EmailVerificationSecret string        `env:"EMAIL_VERIFICATION_SECRET,required,notEmpty"`
	EmailVerificationTTL    time.Duration `env:"EMAIL_VERIFICATION_TTL" envDefault:"15m"`

	// ─────────────────────────────────────
	// Google OAuth
	// ─────────────────────────────────────

	GoogleClientID     string `env:"GOOGLE_CLIENT_ID,required,notEmpty"`
	GoogleClientSecret string `env:"GOOGLE_CLIENT_SECRET,required,notEmpty"`
	GoogleRedirectURL  string `env:"GOOGLE_REDIRECT_URL,required,notEmpty"`
}

func Load() (Config, error) {
	cfg, err := env.ParseAs[Config]()

	if err != nil {
		return Config{}, fmt.Errorf("load environment configuration: %w", err)
	}

	return cfg, nil
}
