package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

type RefreshIssuer struct {
}

func NewRefreshIssuer() *RefreshIssuer {
	return &RefreshIssuer{}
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
