package token

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	ErrSecretTooShort     = errors.New("token secret must be at least 32 bytes")
	ErrInvalidTTL         = errors.New("token ttl must be at least 1s")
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

func (i *AccessIssuer) Generate(subject uuid.UUID) (string, error) {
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

func (i *AccessIssuer) Parse(raw string) (uuid.UUID, error) {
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
		return uuid.Nil, ErrInvalidAccessToken
	}

	c, ok := token.Claims.(*claims)
	if !ok {
		return uuid.Nil, ErrInvalidAccessToken
	}

	subject, err := uuid.Parse(c.Subject)
	if err != nil {
		return uuid.Nil, ErrInvalidAccessToken
	}

	return subject, nil
}
