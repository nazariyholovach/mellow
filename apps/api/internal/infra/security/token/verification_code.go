package token

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"time"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type VerificationCodeConfig struct {
	Secret string
	TTL    time.Duration
}

type VerificationCodeIssuer struct {
	secret string
	ttl    time.Duration
}

func NewVerificationCodeIssuer(cfg VerificationCodeConfig) (*VerificationCodeIssuer, error) {
	if len(cfg.Secret) < 32 {
		return nil, ErrSecretTooShort
	}

	if cfg.TTL < time.Second {
		return nil, ErrInvalidTTL
	}

	return &VerificationCodeIssuer{
		secret: cfg.Secret,
		ttl:    cfg.TTL,
	}, nil
}

func (i *VerificationCodeIssuer) Generate() application.IssuedVerificationCode {
	n, _ := rand.Int(rand.Reader, big.NewInt(1_000_000))
	return application.IssuedVerificationCode{
		Value:     fmt.Sprintf("%06d", n),
		ExpiresAt: kernel.NewTimestamp(time.Now().Add(i.ttl)),
	}
}

func (i *VerificationCodeIssuer) Hash(raw string) string {
	mac := hmac.New(sha256.New, []byte(i.secret))
	mac.Write([]byte(raw))
	return hex.EncodeToString(mac.Sum(nil))
}

func (i *VerificationCodeIssuer) Compare(raw, hashed string) bool {
	return hmac.Equal([]byte(i.Hash(raw)), []byte(hashed))
}
