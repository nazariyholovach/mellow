package env

import (
	"testing"

	"github.com/caarlos0/env/v11"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	t.Run("Load", func(t *testing.T) {

		t.Run("should load default values", func(t *testing.T) {
			cfg, err := env.ParseAsWithOptions[Config](
				env.Options{
					Environment: map[string]string{},
				},
			)

			require.NoError(t, err)
			assert.Equal(t, "development", cfg.AppEnv)
			assert.Equal(t, 8080, cfg.Port)
		})

		t.Run("should load custom values", func(t *testing.T) {
			cfg, err := env.ParseAsWithOptions[Config](
				env.Options{
					Environment: map[string]string{
						"APP_ENV":  "production",
						"API_PORT": "9090",
					},
				},
			)

			require.NoError(t, err)
			assert.Equal(t, "production", cfg.AppEnv)
			assert.Equal(t, 9090, cfg.Port)
		})
	})
}
