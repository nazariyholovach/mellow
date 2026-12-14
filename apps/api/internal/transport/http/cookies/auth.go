package cookies

import (
	"net/http"

	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

const refreshTokenCookie = "refresh_token"

func SetRefreshToken(w http.ResponseWriter, token string, expiresAt kernel.Timestamp) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshTokenCookie,
		Value:    token,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/graphql",
		Expires:  expiresAt.Time(),
	})
}

func ClearRefreshToken(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshTokenCookie,
		Value:    "",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/graphql",
		MaxAge:   -1,
	})
}

func GetRefreshToken(r *http.Request) string {
	cookie, err := r.Cookie(refreshTokenCookie)
	if err != nil {
		return ""
	}

	return cookie.Value
}
