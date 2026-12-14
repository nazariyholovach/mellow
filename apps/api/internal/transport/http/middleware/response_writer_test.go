package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithResponseWriter(t *testing.T) {
	t.Run("should expose the response writer to the handler through the context", func(t *testing.T) {
		rec := httptest.NewRecorder()
		var got http.ResponseWriter
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got = ResponseWriterFrom(r.Context())
		})

		WithResponseWriter(handler).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

		require.NotNil(t, got)
		assert.Same(t, rec, got)
	})

	t.Run("should let the handler write through the writer from the context", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.SetCookie(ResponseWriterFrom(r.Context()), &http.Cookie{Name: "name", Value: "value"})
		})

		WithResponseWriter(handler).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

		cookies := rec.Result().Cookies()
		require.Len(t, cookies, 1)
		assert.Equal(t, "name", cookies[0].Name)
		assert.Equal(t, "value", cookies[0].Value)
	})
}

func TestResponseWriterFrom(t *testing.T) {
	t.Run("should panic when the middleware is not installed", func(t *testing.T) {
		assert.Panics(t, func() {
			ResponseWriterFrom(context.Background())
		})
	})
}
