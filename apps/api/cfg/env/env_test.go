package env

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	t.Run("should load defaults when only required variables are set", func(t *testing.T) {
		t.Setenv("APP_ENV", "")
		t.Setenv("API_PORT", "")
		t.Setenv("ACCESS_TOKEN_TTL", "")
		t.Setenv("REFRESH_TOKEN_TTL", "")
		t.Setenv("DATABASE_URL", "postgres://localhost:5432/mellow")
		t.Setenv("ACCESS_TOKEN_SECRET", "secret")

		cfg, err := Load()

		require.NoError(t, err)
		assert.Equal(t, Config{
			AppEnv:            "development",
			Port:              8080,
			DatabaseURL:       "postgres://localhost:5432/mellow",
			AccessTokenSecret: "secret",
			AccessTokenTTL:    15 * time.Minute,
			RefreshTokenTTL:   168 * time.Hour,
		}, cfg)
	})

	t.Run("should load custom values", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("API_PORT", "9090")
		t.Setenv("DATABASE_URL", "postgres://db:5432/mellow")
		t.Setenv("ACCESS_TOKEN_SECRET", "secret")
		t.Setenv("ACCESS_TOKEN_TTL", "5m")
		t.Setenv("REFRESH_TOKEN_TTL", "24h")

		cfg, err := Load()

		require.NoError(t, err)
		assert.Equal(t, Config{
			AppEnv:            "production",
			Port:              9090,
			DatabaseURL:       "postgres://db:5432/mellow",
			AccessTokenSecret: "secret",
			AccessTokenTTL:    5 * time.Minute,
			RefreshTokenTTL:   24 * time.Hour,
		}, cfg)
	})

	t.Run("should return error when access token secret is missing", func(t *testing.T) {
		t.Setenv("ACCESS_TOKEN_SECRET", "")
		t.Setenv("DATABASE_URL", "postgres://localhost:5432/mellow")

		cfg, err := Load()

		assert.ErrorContains(t, err, "ACCESS_TOKEN_SECRET")
		assert.Equal(t, Config{}, cfg)
	})

	t.Run("should return error when database url is missing", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "")
		t.Setenv("ACCESS_TOKEN_SECRET", "secret")

		cfg, err := Load()

		assert.ErrorContains(t, err, "DATABASE_URL")
		assert.Equal(t, Config{}, cfg)
	})
}

