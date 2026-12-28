package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"
)

const requestTimeout = 10 * time.Second

type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type Google struct {
	config      oauth2.Config
	userInfoURL string
}

func NewGoogle(cfg GoogleConfig) *Google {
	return &Google{
		config: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Endpoint:     endpoints.Google,
			Scopes:       []string{"openid", "email"},
		},
		userInfoURL: "https://openidconnect.googleapis.com/v1/userinfo",
	}
}

func (g *Google) AuthURL(state, verifier string) string {
	return g.config.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))
}

func (g *Google) GetUser(ctx context.Context, code, verifier string) (*application.OAuthUserProjection, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	token, err := g.config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, fmt.Errorf("exchange google code: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.userInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create google user request: %w", err)
	}

	res, err := g.config.Client(ctx, token).Do(req)
	if err != nil {
		return nil, fmt.Errorf("get google user: %w", err)
	}
	defer func() {
		_ = res.Body.Close()
	}()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get google user: unexpected status %d", res.StatusCode)
	}

	var user struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
	}
	if err := json.NewDecoder(res.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("decode google user: %w", err)
	}

	email, err := kernel.NewEmail(user.Email)
	if err != nil {
		return nil, fmt.Errorf("parse google email: %w", err)
	}

	return &application.OAuthUserProjection{
		ProviderUserID: user.Sub,
		Email:          email,
		EmailVerified:  user.EmailVerified,
	}, nil
}
