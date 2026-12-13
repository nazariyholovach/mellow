package token

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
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

func (i *AccessIssuer) Generate(subject kernel.UUID) (string, error) {
	now := time.Now()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(i.ttl)),
		},
	})

	return token.SignedString(i.secret)
}

func (i *AccessIssuer) Parse(raw string) (kernel.UUID, error) {
	token, err := jwt.ParseWithClaims(
		raw,
		&claims{},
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

	c, ok := token.Claims.(*claims)
	if !ok {
		return kernel.UUID{}, ErrInvalidAccessToken
	}

	subject, err := kernel.ParseUUID(c.Subject)
	if err != nil {
		return kernel.UUID{}, ErrInvalidAccessToken
	}

	return subject, nil
}

func (i *AccessIssuer) ExpiresAt() kernel.Timestamp {
	return kernel.NewTimestamp(time.Now().Add(i.ttl))
}
