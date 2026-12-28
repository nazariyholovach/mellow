package application

import (
	"crypto/rand"
	"fmt"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type CreateOAuthURLInput struct {
	Provider domain.OAuthProviderName
}

type CreateOAuthURLOutput struct {
	URL      kernel.URL
	State    string
	Verifier string
}

type CreateOAuthURL struct {
	providers map[domain.OAuthProviderName]OAuthProvider
}

func NewCreateOAuthURL(providers map[domain.OAuthProviderName]OAuthProvider) *CreateOAuthURL {
	return &CreateOAuthURL{
		providers: providers,
	}
}

func (c *CreateOAuthURL) Execute(input CreateOAuthURLInput) (*CreateOAuthURLOutput, error) {
	provider, ok := c.providers[input.Provider]
	if !ok {
		return nil, ErrUnknownOAuthProvider
	}

	state := rand.Text()

	// PKCE requires at least 43 characters, and one rand.Text returns only 26.
	verifier := rand.Text() + rand.Text()

	url, err := kernel.NewURL(provider.AuthURL(state, verifier))
	if err != nil {
		return nil, fmt.Errorf("parse oauth url: %w", err)
	}

	return &CreateOAuthURLOutput{
		URL:      url,
		State:    state,
		Verifier: verifier,
	}, nil
}
