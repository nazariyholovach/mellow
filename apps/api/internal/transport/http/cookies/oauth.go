package cookies

import (
	"net/http"
	"time"
)

const (
	oauthStateCookie    = "oauth_state"
	oauthVerifierCookie = "oauth_verifier"

	oauthLoginTTL = 10 * time.Minute
)

func SetOAuthLogin(w http.ResponseWriter, state, verifier string) {
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookie,
		Value:    state,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/graphql",
		MaxAge:   int(oauthLoginTTL.Seconds()),
	})
	http.SetCookie(w, &http.Cookie{
		Name:     oauthVerifierCookie,
		Value:    verifier,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/graphql",
		MaxAge:   int(oauthLoginTTL.Seconds()),
	})
}

func ClearOAuthLogin(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookie,
		Value:    "",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/graphql",
		MaxAge:   -1,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     oauthVerifierCookie,
		Value:    "",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/graphql",
		MaxAge:   -1,
	})
}

func GetOAuthLogin(r *http.Request) (state, verifier string) {
	stateCookie, err := r.Cookie(oauthStateCookie)
	if err != nil {
		return "", ""
	}

	verifierCookie, err := r.Cookie(oauthVerifierCookie)
	if err != nil {
		return "", ""
	}

	return stateCookie.Value, verifierCookie.Value
}
