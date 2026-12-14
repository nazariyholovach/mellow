package cookies

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetRefreshToken(t *testing.T) {
	t.Run("should set refresh token cookie", func(t *testing.T) {
		rec := httptest.NewRecorder()
		expiresAt := kernel.NewTimestamp(time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC))

		SetRefreshToken(rec, "refresh-token", expiresAt)

		cookies := rec.Result().Cookies()
		require.Len(t, cookies, 1)
		cookie := cookies[0]
		assert.Equal(t, "refresh_token", cookie.Name)
		assert.Equal(t, "refresh-token", cookie.Value)
		assert.True(t, cookie.HttpOnly)
		assert.True(t, cookie.Secure)
		assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
		assert.Equal(t, "/graphql", cookie.Path)
		assert.True(t, cookie.Expires.Equal(expiresAt.Time()))
	})
}

func TestClearRefreshToken(t *testing.T) {
	t.Run("should expire refresh token cookie", func(t *testing.T) {
		rec := httptest.NewRecorder()

		ClearRefreshToken(rec)

		cookies := rec.Result().Cookies()
		require.Len(t, cookies, 1)
		cookie := cookies[0]
		assert.Equal(t, "refresh_token", cookie.Name)
		assert.Empty(t, cookie.Value)
		assert.Negative(t, cookie.MaxAge)
		assert.True(t, cookie.HttpOnly)
		assert.True(t, cookie.Secure)
		assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
		assert.Equal(t, "/graphql", cookie.Path)
	})

	t.Run("should keep the name and path of the set cookie so the browser deletes it", func(t *testing.T) {
		setRec := httptest.NewRecorder()
		SetRefreshToken(setRec, "refresh-token", kernel.NewTimestamp(time.Now().Add(time.Hour)))
		clearRec := httptest.NewRecorder()

		ClearRefreshToken(clearRec)

		setCookies := setRec.Result().Cookies()
		clearCookies := clearRec.Result().Cookies()
		require.Len(t, setCookies, 1)
		require.Len(t, clearCookies, 1)
		assert.Equal(t, setCookies[0].Name, clearCookies[0].Name)
		assert.Equal(t, setCookies[0].Path, clearCookies[0].Path)
	})
}

func TestGetRefreshToken(t *testing.T) {
	t.Run("should read the refresh token set by SetRefreshToken", func(t *testing.T) {
		rec := httptest.NewRecorder()
		SetRefreshToken(rec, "refresh-token", kernel.NewTimestamp(time.Now().Add(time.Hour)))
		req := httptest.NewRequest(http.MethodPost, "/graphql", nil)
		for _, cookie := range rec.Result().Cookies() {
			req.AddCookie(cookie)
		}

		assert.Equal(t, "refresh-token", GetRefreshToken(req))
	})

	t.Run("should return empty string when the cookie is missing", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/graphql", nil)

		assert.Empty(t, GetRefreshToken(req))
	})
}
