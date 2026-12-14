package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type RefreshConfig struct {
	TTL time.Duration
}

type RefreshIssuer struct {
	ttl time.Duration
}

func NewRefreshIssuer(cfg RefreshConfig) (*RefreshIssuer, error) {
	if cfg.TTL < time.Second {
		return nil, ErrInvalidTTL
	}

	return &RefreshIssuer{
		ttl: cfg.TTL,
	}, nil
}

func (i *RefreshIssuer) Generate() application.IssuedRefreshToken {
	raw := make([]byte, 32)
	rand.Read(raw)

	return application.IssuedRefreshToken{
		Value:     hex.EncodeToString(raw),
		ExpiresAt: kernel.NewTimestamp(time.Now().Add(i.ttl)),
	}
}

func (i *RefreshIssuer) Hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
