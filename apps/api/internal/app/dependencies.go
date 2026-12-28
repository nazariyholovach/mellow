package app

import (
	"context"
	"fmt"

	"github.com/nazariyholovach/mellow/apps/api/cfg/env"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/emailer"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/oauth"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/security/password"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/security/token"
)

type dependencies struct {
	accessIssuer           *token.AccessIssuer
	refreshIssuer          *token.RefreshIssuer
	verificationCodeIssuer *token.VerificationCodeIssuer
	googleProvider         *oauth.Google
	hasher                 *password.Hasher
	database               *db.Database
	emailer                *emailer.Sender
}

func newDependencies(ctx context.Context, cfg env.Config) (*dependencies, error) {
	accessIssuer, err := token.NewAccessIssuer(token.AccessConfig{
		Secret: []byte(cfg.AccessTokenSecret),
		TTL:    cfg.AccessTokenTTL,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize access token issuer: %w", err)
	}

	refreshIssuer, err := token.NewRefreshIssuer(token.RefreshConfig{
		TTL: cfg.RefreshTokenTTL,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize refresh token issuer: %w", err)
	}

	verificationCodeIssuer, err := token.NewVerificationCodeIssuer(token.VerificationCodeConfig{
		Secret: cfg.EmailVerificationSecret,
		TTL:    cfg.EmailVerificationTTL,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize verification issuer: %w", err)
	}

	googleProvider := oauth.NewGoogle(oauth.GoogleConfig{
		ClientID:     cfg.GoogleClientID,
		ClientSecret: cfg.GoogleClientSecret,
		RedirectURL:  cfg.GoogleRedirectURL,
	})

	hasher := password.NewHasher()

	database, err := db.NewDatabase(ctx, db.Config{
		URL: cfg.DatabaseURL,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}

	emailSender := emailer.NewSender(emailer.Config{
		APIKey: cfg.ResendAPIKey,
		From:   cfg.EmailFrom,
	})

	return &dependencies{
		accessIssuer:           accessIssuer,
		refreshIssuer:          refreshIssuer,
		verificationCodeIssuer: verificationCodeIssuer,
		googleProvider:         googleProvider,
		hasher:                 hasher,
		database:               database,
		emailer:                emailSender,
	}, nil
}

func (d *dependencies) Close() {
	d.database.Close()
}
