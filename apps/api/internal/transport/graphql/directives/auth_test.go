package directives

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/security/token"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/nazariyholovach/mellow/apps/api/internal/transport/http/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuth(t *testing.T) {
	t.Run("should call the resolver when the request is authenticated", func(t *testing.T) {
		accessIssuer, err := token.NewAccessIssuer(token.AccessConfig{
			Secret: []byte("test-secret-that-is-at-least-32-bytes"),
			TTL:    15 * time.Minute,
		})
		require.NoError(t, err)
		accessToken, err := accessIssuer.Generate(kernel.NewUUID(uuid.New()))
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Header.Set("Authorization", "Bearer "+accessToken.Value)

		var result any
		var authErr error
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			result, authErr = Auth(r.Context(), nil, func(ctx context.Context) (any, error) {
				return "resolved", nil
			})
		})

		middleware.WithAuth(accessIssuer)(handler).ServeHTTP(httptest.NewRecorder(), req)

		require.NoError(t, authErr)
		assert.Equal(t, "resolved", result)
	})

	t.Run("should return the resolver error when the request is authenticated", func(t *testing.T) {
		resolverErr := errors.New("resolver failed")
		accessIssuer, err := token.NewAccessIssuer(token.AccessConfig{
			Secret: []byte("test-secret-that-is-at-least-32-bytes"),
			TTL:    15 * time.Minute,
		})
		require.NoError(t, err)
		accessToken, err := accessIssuer.Generate(kernel.NewUUID(uuid.New()))
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Header.Set("Authorization", "Bearer "+accessToken.Value)

		var authErr error
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, authErr = Auth(r.Context(), nil, func(ctx context.Context) (any, error) {
				return nil, resolverErr
			})
		})

		middleware.WithAuth(accessIssuer)(handler).ServeHTTP(httptest.NewRecorder(), req)

		assert.ErrorIs(t, authErr, resolverErr)
	})

	t.Run("should return unauthenticated without calling the resolver when there is no user", func(t *testing.T) {
		called := false

		result, err := Auth(context.Background(), nil, func(ctx context.Context) (any, error) {
			called = true
			return "resolved", nil
		})

		assert.ErrorIs(t, err, ErrUnauthenticated)
		assert.Nil(t, result)
		assert.False(t, called)
	})
}
