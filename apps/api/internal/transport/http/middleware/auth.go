package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type AccessTokenParser interface {
	Parse(raw string) (kernel.UUID, error)
}

type userIDKey struct{}

func WithAuth(parser AccessTokenParser) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok {
				next.ServeHTTP(w, r)
				return
			}

			userID, err := parser.Parse(raw)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey{}, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func LookupUserID(ctx context.Context) (kernel.UUID, bool) {
	userID, ok := ctx.Value(userIDKey{}).(kernel.UUID)
	return userID, ok
}

func UserIDFrom(ctx context.Context) kernel.UUID {
	userID, ok := LookupUserID(ctx)
	if !ok {
		panic("middleware.WithAuth did not authenticate the request")
	}

	return userID
}
