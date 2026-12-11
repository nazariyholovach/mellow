package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/nazariyholovach/mellow/apps/api/cfg/env"
	"github.com/nazariyholovach/mellow/apps/api/internal/infrastructure/security/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validConfig() env.Config {
	return env.Config{
		AppEnv:         "test",
		Port:           9090,
		JWTSecret:      "test-secret-that-is-at-least-32-bytes",
		AccessTokenTTL: 15 * time.Minute,
	}
}

func TestNew(t *testing.T) {
	t.Run("should initialize app with config", func(t *testing.T) {
		cfg := validConfig()

		app, err := New(cfg)

		require.NoError(t, err)
		require.NotNil(t, app)
		assert.Equal(t, ":9090", app.srv.Addr)
		assert.Equal(t, cfg, app.cfg)
	})

	t.Run("should return error when JWT service fails to initialize", func(t *testing.T) {
		cfg := validConfig()
		cfg.JWTSecret = ""

		app, err := New(cfg)

		assert.ErrorIs(t, err, jwt.ErrSecretTooShort)
		assert.Nil(t, app)
	})
}

func TestHealth(t *testing.T) {
	t.Run("should respond with ok status", func(t *testing.T) {
		app, err := New(validConfig())
		require.NoError(t, err)

		recorder := httptest.NewRecorder()
		app.srv.Handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))

		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Equal(t, "application/json", recorder.Header().Get("Content-Type"))
		assert.JSONEq(t, `{"status":"ok"}`, recorder.Body.String())
	})

	t.Run("should reject non-GET method", func(t *testing.T) {
		app, err := New(validConfig())
		require.NoError(t, err)

		recorder := httptest.NewRecorder()
		app.srv.Handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/health", nil))

		assert.Equal(t, http.StatusMethodNotAllowed, recorder.Code)
	})
}
