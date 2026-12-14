package token

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

var (
	ErrSecretTooShort     = errors.New("token secret must be at least 32 bytes")
	ErrInvalidAccessToken = errors.New("invalid token")
)

type AccessConfig struct {
	Secret []byte
	TTL    time.Duration
}

type AccessIssuer struct {
	secret []byte
	ttl    time.Duration
}

type claims struct {
	jwt.RegisteredClaims
}

func NewAccessIssuer(cfg AccessConfig) (*AccessIssuer, error) {
	if len(cfg.Secret) < 32 {
		return nil, ErrSecretTooShort
	}

	if cfg.TTL < time.Second {
		return nil, ErrInvalidTTL
	}

	return &AccessIssuer{
		secret: cfg.Secret,
		ttl:    cfg.TTL,
	}, nil
}

func (i *AccessIssuer) Generate(subject kernel.UUID) (application.IssuedAccessToken, error) {
	now := time.Now()
	expiresAt := jwt.NewNumericDate(now.Add(i.ttl))

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: expiresAt,
		},
	})

	signed, err := token.SignedString(i.secret)
	if err != nil {
		return application.IssuedAccessToken{}, err
	}

	return application.IssuedAccessToken{
		Value:     signed,
		ExpiresAt: kernel.NewTimestamp(expiresAt.Time),
	}, nil
}

func (i *AccessIssuer) Parse(raw string) (kernel.UUID, error) {
	var tokenClaims claims
	token, err := jwt.ParseWithClaims(
		raw,
		&tokenClaims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, ErrInvalidAccessToken
			}

			return i.secret, nil
		},
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid {
		return kernel.UUID{}, ErrInvalidAccessToken
	}

	subject, err := kernel.ParseUUID(tokenClaims.Subject)
	if err != nil {
		return kernel.UUID{}, ErrInvalidAccessToken
	}

	return subject, nil
}
