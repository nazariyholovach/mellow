package token

import "errors"

var (
	ErrInvalidTTL     = errors.New("token ttl must be at least 1s")
	ErrSecretTooShort = errors.New("secret must be at least 32 bytes")
)
