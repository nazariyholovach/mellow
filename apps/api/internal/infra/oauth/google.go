package oauth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"
)

var ErrMissingIDToken = errors.New("missing id token")

const (
	requestTimeout = 10 * time.Second
	googleIssuer   = "https://accounts.google.com"
)

type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type Google struct {
	config oauth2.Config
}

type googleClaims struct {
	jwt.RegisteredClaims
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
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

	idToken, ok := token.Extra("id_token").(string)
	if !ok {
		return nil, ErrMissingIDToken
	}

	// The token comes straight from Google over HTTPS, so its signature does not need to be checked.
	var claims googleClaims
	if _, _, err := jwt.NewParser().ParseUnverified(idToken, &claims); err != nil {
		return nil, fmt.Errorf("parse google id token: %w", err)
	}

	validator := jwt.NewValidator(
		jwt.WithIssuer(googleIssuer),
		jwt.WithAudience(g.config.ClientID),
		jwt.WithExpirationRequired(),
	)
	if err := validator.Validate(claims); err != nil {
		return nil, fmt.Errorf("validate google id token: %w", err)
	}

	email, err := kernel.NewEmail(claims.Email)
	if err != nil {
		return nil, fmt.Errorf("parse google email: %w", err)
	}

	return &application.OAuthUserProjection{
		ProviderUserID: claims.Subject,
		Email:          email,
		EmailVerified:  claims.EmailVerified,
	}, nil
}
