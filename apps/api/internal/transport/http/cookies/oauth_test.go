package cookies

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetOAuthLogin(t *testing.T) {
	t.Run("should set state and verifier cookies for ten minutes", func(t *testing.T) {
		rec := httptest.NewRecorder()

		SetOAuthLogin(rec, "state", "verifier")

		cookies := rec.Result().Cookies()
		require.Len(t, cookies, 2)
		assert.Equal(t, "oauth_state", cookies[0].Name)
		assert.Equal(t, "state", cookies[0].Value)
		assert.Equal(t, "oauth_verifier", cookies[1].Name)
		assert.Equal(t, "verifier", cookies[1].Value)
		for _, cookie := range cookies {
			assert.True(t, cookie.HttpOnly, cookie.Name)
			assert.True(t, cookie.Secure, cookie.Name)
			assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite, cookie.Name)
			assert.Equal(t, "/graphql", cookie.Path, cookie.Name)
			assert.Equal(t, 600, cookie.MaxAge, cookie.Name)
		}
	})
}

func TestClearOAuthLogin(t *testing.T) {
	t.Run("should expire the cookies set by SetOAuthLogin", func(t *testing.T) {
		setRec := httptest.NewRecorder()
		SetOAuthLogin(setRec, "state", "verifier")
		clearRec := httptest.NewRecorder()

		ClearOAuthLogin(clearRec)

		setCookies := setRec.Result().Cookies()
		clearCookies := clearRec.Result().Cookies()
		require.Len(t, clearCookies, len(setCookies))
		for i, cookie := range clearCookies {
			assert.Equal(t, setCookies[i].Name, cookie.Name)
			assert.Equal(t, setCookies[i].Path, cookie.Path)
			assert.Empty(t, cookie.Value, cookie.Name)
			assert.Negative(t, cookie.MaxAge, cookie.Name)
		}
	})
}

func TestGetOAuthLogin(t *testing.T) {
	t.Run("should read the values set by SetOAuthLogin", func(t *testing.T) {
		rec := httptest.NewRecorder()
		SetOAuthLogin(rec, "state", "verifier")
		req := httptest.NewRequest(http.MethodPost, "/graphql", nil)
		for _, cookie := range rec.Result().Cookies() {
			req.AddCookie(cookie)
		}

		state, verifier := GetOAuthLogin(req)

		assert.Equal(t, "state", state)
		assert.Equal(t, "verifier", verifier)
	})

	t.Run("should return empty strings when either cookie is missing", func(t *testing.T) {
		for _, name := range []string{"oauth_state", "oauth_verifier"} {
			req := httptest.NewRequest(http.MethodPost, "/graphql", nil)
			req.AddCookie(&http.Cookie{Name: name, Value: "value"})

			state, verifier := GetOAuthLogin(req)

			assert.Empty(t, state, name)
			assert.Empty(t, verifier, name)
		}
	})
}
