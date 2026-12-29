package oauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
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
		idToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"iss":            "https://accounts.google.com",
			"aud":            "client-id",
			"exp":            time.Now().Add(time.Hour).Unix(),
			"sub":            "109876543210987654321",
			"email":          "user@example.com",
			"email_verified": true,
		}).SignedString([]byte("key"))
		require.NoError(t, err)

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "code", r.FormValue("code"))
			assert.Equal(t, "verifier", r.FormValue("code_verifier"))
			assert.Equal(t, "http://localhost:3000/auth/google/callback", r.FormValue("redirect_uri"))
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"access_token": "google-token", "id_token": idToken})
		}))
		defer server.Close()

		google := NewGoogle(GoogleConfig{
			ClientID:     "client-id",
			ClientSecret: "client-secret",
			RedirectURL:  "http://localhost:3000/auth/google/callback",
		})
		google.config.Endpoint.TokenURL = server.URL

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

	t.Run("should return error when google token response is unusable", func(t *testing.T) {
		responses := []struct {
			status  int
			body    string
			message string
		}{
			{http.StatusBadRequest, `{"error":"invalid_grant"}`, "exchange google code"},
			{http.StatusOK, `{"access_token":"google-token"}`, "missing id token"},
			{http.StatusOK, `{"access_token":"google-token","id_token":"not-a-token"}`, "parse google id token"},
		}

		for _, response := range responses {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(response.status)
				_, _ = w.Write([]byte(response.body))
			}))

			google := NewGoogle(GoogleConfig{ClientID: "client-id"})
			google.config.Endpoint.TokenURL = server.URL

			user, err := google.GetUser(context.Background(), "code", "verifier")
			server.Close()

			assert.ErrorContains(t, err, response.message)
			assert.Nil(t, user)
		}
	})

	t.Run("should return error when id token claims are invalid", func(t *testing.T) {
		tests := []struct {
			claim   string
			value   any
			message string
		}{
			{"iss", "https://accounts.example.com", "token has invalid issuer"},
			{"iss", nil, "iss claim is required"},
			{"aud", "another-client-id", "token has invalid audience"},
			{"aud", nil, "aud claim is required"},
			{"exp", time.Now().Add(-time.Hour).Unix(), "token is expired"},
			{"exp", nil, "exp claim is required"},
			{"email", nil, "parse google email"},
		}

		for _, test := range tests {
			claims := jwt.MapClaims{
				"iss":            "https://accounts.google.com",
				"aud":            "client-id",
				"exp":            time.Now().Add(time.Hour).Unix(),
				"sub":            "109876543210987654321",
				"email":          "user@example.com",
				"email_verified": true,
			}
			claims[test.claim] = test.value

			idToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("key"))
			require.NoError(t, err)

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]string{"access_token": "google-token", "id_token": idToken})
			}))

			google := NewGoogle(GoogleConfig{ClientID: "client-id"})
			google.config.Endpoint.TokenURL = server.URL

			user, err := google.GetUser(context.Background(), "code", "verifier")
			server.Close()

			assert.ErrorContains(t, err, test.message)
			assert.Nil(t, user)
		}
	})
}
