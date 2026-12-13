package token

import "errors"

var (
	ErrInvalidTTL = errors.New("token ttl must be at least 1s")
)
