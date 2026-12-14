package middleware

import (
	"context"
	"net/http"
)

type responseWriterKey struct{}

func WithResponseWriter(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), responseWriterKey{}, w)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ResponseWriterFrom(ctx context.Context) http.ResponseWriter {
	w, ok := ctx.Value(responseWriterKey{}).(http.ResponseWriter)
	if !ok {
		panic("middleware.WithResponseWriter is not installed")
	}

	return w
}
