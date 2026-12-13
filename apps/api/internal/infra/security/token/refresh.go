package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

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

func (i *RefreshIssuer) Generate() string {
	raw := make([]byte, 32)
	rand.Read(raw)

	return hex.EncodeToString(raw)
}

func (i *RefreshIssuer) Hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (i *RefreshIssuer) ExpiresAt() kernel.Timestamp {
	return kernel.NewTimestamp(time.Now().Add(i.ttl))
}
