package oauth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
)

func TestGoogleAuthURL(t *testing.T) {
	google := NewGoogle(GoogleConfig{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURL:  "http://localhost:3000/auth/google/callback",
	})

	authURL, err := url.Parse(google.AuthURL("state", "verifier"))

	require.NoError(t, err)
	assert.Equal(t, "accounts.google.com", authURL.Host)
	assert.Equal(t, url.Values{
		"client_id":             {"client-id"},
		"redirect_uri":          {"http://localhost:3000/auth/google/callback"},
		"response_type":         {"code"},
		"scope":                 {"openid email"},
		"state":                 {"state"},
		"code_challenge":        {oauth2.S256ChallengeFromVerifier("verifier")},
		"code_challenge_method": {"S256"},
	}, authURL.Query())
}

func TestGoogleGetUser(t *testing.T) {
	t.Run("should exchange code and return google user", func(t *testing.T) {
		mux := http.NewServeMux()

		mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "code", r.FormValue("code"))
			assert.Equal(t, "verifier", r.FormValue("code_verifier"))
			assert.Equal(t, "http://localhost:3000/auth/google/callback", r.FormValue("redirect_uri"))
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"google-token","token_type":"Bearer"}`))
		})

		mux.HandleFunc("GET /userinfo", func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "Bearer google-token", r.Header.Get("Authorization"))
			_, _ = w.Write([]byte(`{"sub":"109876543210987654321","email":"user@example.com","email_verified":true}`))
		})

		server := httptest.NewServer(mux)
		defer server.Close()

		google := NewGoogle(GoogleConfig{
			ClientID:     "client-id",
			ClientSecret: "client-secret",
			RedirectURL:  "http://localhost:3000/auth/google/callback",
		})
		google.config.Endpoint.TokenURL = server.URL + "/token"
		google.userInfoURL = server.URL + "/userinfo"

		email, err := kernel.NewEmail("user@example.com")
		require.NoError(t, err)

		user, err := google.GetUser(context.Background(), "code", "verifier")

		require.NoError(t, err)
		assert.Equal(t, &application.OAuthUserProjection{
			ProviderUserID: "109876543210987654321",
			Email:          email,
			EmailVerified:  true,
		}, user)
	})

	t.Run("should return error when google response is unusable", func(t *testing.T) {
		validToken := `{"access_token":"google-token","token_type":"Bearer"}`
		responses := []struct {
			tokenStatus int
			token       string
			userStatus  int
			user        string
			message     string
		}{
			{http.StatusBadRequest, `{"error":"invalid_grant"}`, http.StatusOK, `{}`, "exchange google code"},
			{http.StatusOK, validToken, http.StatusUnauthorized, `{}`, "unexpected status 401"},
			{http.StatusOK, validToken, http.StatusOK, `not-json`, "decode google user"},
			{http.StatusOK, validToken, http.StatusOK, `{"sub":"1"}`, "parse google email"},
		}

		for _, response := range responses {
			mux := http.NewServeMux()

			mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(response.tokenStatus)
				_, _ = w.Write([]byte(response.token))
			})

			mux.HandleFunc("GET /userinfo", func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(response.userStatus)
				_, _ = w.Write([]byte(response.user))
			})

			server := httptest.NewServer(mux)

			google := NewGoogle(GoogleConfig{})
			google.config.Endpoint.TokenURL = server.URL + "/token"
			google.userInfoURL = server.URL + "/userinfo"

			user, err := google.GetUser(context.Background(), "code", "verifier")
			server.Close()

			assert.ErrorContains(t, err, response.message)
			assert.Nil(t, user)
		}
	})
}
