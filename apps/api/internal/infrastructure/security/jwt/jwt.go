package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	ErrSecretTooShort = errors.New("jwt secret must be at least 32 bytes")
	ErrInvalidTTL     = errors.New("jwt ttl must be at least 1s")
	ErrInvalidToken   = errors.New("invalid token")
)

type Config struct {
	Secret []byte
	TTL    time.Duration
}

type Service struct {
	secret []byte
	ttl    time.Duration
}

type сlaims struct {
	jwt.RegisteredClaims
}

func New(cfg Config) (*Service, error) {
	if len(cfg.Secret) < 32 {
		return nil, ErrSecretTooShort
	}

	if cfg.TTL < time.Second {
		return nil, ErrInvalidTTL
	}

	return &Service{
		secret: cfg.Secret,
		ttl:    cfg.TTL,
	}, nil
}

func (s *Service) Generate(userID uuid.UUID) (string, error) {
	now := time.Now()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, сlaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		},
	})

	return token.SignedString(s.secret)
}

func (s *Service) Parse(raw string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(
		raw,
		&сlaims{},
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, ErrInvalidToken
			}

			return s.secret, nil
		},
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid {
		return uuid.Nil, ErrInvalidToken
	}

	c, ok := token.Claims.(*сlaims)
	if !ok {
		return uuid.Nil, ErrInvalidToken
	}

	userID, err := uuid.Parse(c.Subject)
	if err != nil {
		return uuid.Nil, ErrInvalidToken
	}

	return userID, nil
}
