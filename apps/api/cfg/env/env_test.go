package env

import (
	"testing"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	fields, err := env.GetFieldParams(&Config{})
	require.NoError(t, err)

	t.Run("should load defaults when only required variables are set", func(t *testing.T) {
		for _, field := range fields {
			if field.Required {
				t.Setenv(field.Key, "value")
			}
			if field.HasDefaultValue {
				t.Setenv(field.Key, "")
			}
		}

		cfg, err := Load()

		require.NoError(t, err)
		assert.Equal(t, "development", cfg.AppEnv)
		assert.Equal(t, 8080, cfg.Port)
		assert.Equal(t, 15*time.Minute, cfg.AccessTokenTTL)
		assert.Equal(t, 168*time.Hour, cfg.RefreshTokenTTL)
	})

	t.Run("should load custom values", func(t *testing.T) {
		for _, field := range fields {
			if field.Required {
				t.Setenv(field.Key, "value")
			}
		}
		t.Setenv("APP_ENV", "production")
		t.Setenv("API_PORT", "9090")
		t.Setenv("DATABASE_URL", "postgres://db:5432/mellow")
		t.Setenv("ACCESS_TOKEN_TTL", "5m")
		t.Setenv("REFRESH_TOKEN_TTL", "24h")

		cfg, err := Load()

		require.NoError(t, err)
		assert.Equal(t, "production", cfg.AppEnv)
		assert.Equal(t, 9090, cfg.Port)
		assert.Equal(t, "postgres://db:5432/mellow", cfg.DatabaseURL)
		assert.Equal(t, 5*time.Minute, cfg.AccessTokenTTL)
		assert.Equal(t, 24*time.Hour, cfg.RefreshTokenTTL)
	})

	for _, missing := range fields {
		if !missing.Required {
			continue
		}

		t.Run("should return error when "+missing.Key+" is missing", func(t *testing.T) {
			for _, field := range fields {
				if field.Required {
					t.Setenv(field.Key, "value")
				}
			}
			t.Setenv(missing.Key, "")

			cfg, err := Load()

			assert.ErrorContains(t, err, missing.Key)
			assert.Equal(t, Config{}, cfg)
		})
	}
}
