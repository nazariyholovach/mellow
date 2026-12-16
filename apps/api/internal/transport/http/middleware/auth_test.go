package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
)

func TestWithAuth(t *testing.T) {
	t.Run("should expose the user id from a valid bearer token through the context", func(t *testing.T) {
		userID := kernel.NewUUID(uuid.New())
		parser := NewMockAccessTokenParser(t)
		parser.EXPECT().Parse("access-token").Return(userID, nil)
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Header.Set("Authorization", "Bearer access-token")
		var got kernel.UUID
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got = UserIDFrom(r.Context())
		})

		WithAuth(parser)(handler).ServeHTTP(httptest.NewRecorder(), req)

		assert.Equal(t, userID, got)
	})

	t.Run("should match the bearer scheme case-insensitively and keep the token case", func(t *testing.T) {
		userID := kernel.NewUUID(uuid.New())
		parser := NewMockAccessTokenParser(t)
		parser.EXPECT().Parse("Access-Token").Return(userID, nil)
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Header.Set("Authorization", "bearer Access-Token")
		var got kernel.UUID
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got = UserIDFrom(r.Context())
		})

		WithAuth(parser)(handler).ServeHTTP(httptest.NewRecorder(), req)

		assert.Equal(t, userID, got)
	})

	t.Run("should pass the request through without a user when the header is missing", func(t *testing.T) {
		parser := NewMockAccessTokenParser(t)
		called := false
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
			assert.Panics(t, func() {
				UserIDFrom(r.Context())
			})
		})

		WithAuth(parser)(handler).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/", nil))

		assert.True(t, called)
	})

	t.Run("should pass the request through without a user when the scheme is not bearer", func(t *testing.T) {
		parser := NewMockAccessTokenParser(t)
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Header.Set("Authorization", "Basic dXNlcjpwYXNz")
		called := false
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
			assert.Panics(t, func() {
				UserIDFrom(r.Context())
			})
		})

		WithAuth(parser)(handler).ServeHTTP(httptest.NewRecorder(), req)

		assert.True(t, called)
	})

	t.Run("should pass the request through without a user when the token is invalid", func(t *testing.T) {
		parser := NewMockAccessTokenParser(t)
		parser.EXPECT().Parse("invalid-token").Return(kernel.UUID{}, errors.New("invalid token"))
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Header.Set("Authorization", "Bearer invalid-token")
		called := false
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
			assert.Panics(t, func() {
				UserIDFrom(r.Context())
			})
		})

		WithAuth(parser)(handler).ServeHTTP(httptest.NewRecorder(), req)

		assert.True(t, called)
	})
}

func TestUserIDFrom(t *testing.T) {
	t.Run("should panic when the middleware is not installed", func(t *testing.T) {
		assert.Panics(t, func() {
			UserIDFrom(context.Background())
		})
	})
}

func TestLookupUserID(t *testing.T) {
	t.Run("should return the user id when the request is authenticated", func(t *testing.T) {
		userID := kernel.NewUUID(uuid.New())
		parser := NewMockAccessTokenParser(t)
		parser.EXPECT().Parse("access-token").Return(userID, nil)
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Header.Set("Authorization", "Bearer access-token")
		var got kernel.UUID
		var found bool
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got, found = LookupUserID(r.Context())
		})

		WithAuth(parser)(handler).ServeHTTP(httptest.NewRecorder(), req)

		assert.True(t, found)
		assert.Equal(t, userID, got)
	})

	t.Run("should report no user when the request is not authenticated", func(t *testing.T) {
		userID, found := LookupUserID(context.Background())

		assert.False(t, found)
		assert.Equal(t, kernel.UUID{}, userID)
	})
}
