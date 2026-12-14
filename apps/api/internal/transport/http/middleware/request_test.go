package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithRequest(t *testing.T) {
	t.Run("should expose the request to the handler through the context", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.AddCookie(&http.Cookie{Name: "name", Value: "value"})
		var got *http.Request
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got = RequestFrom(r.Context())
		})

		WithRequest(handler).ServeHTTP(httptest.NewRecorder(), req)

		require.NotNil(t, got)
		cookie, err := got.Cookie("name")
		require.NoError(t, err)
		assert.Equal(t, "value", cookie.Value)
	})
}

func TestRequestFrom(t *testing.T) {
	t.Run("should panic when the middleware is not installed", func(t *testing.T) {
		assert.Panics(t, func() {
			RequestFrom(context.Background())
		})
	})
}
