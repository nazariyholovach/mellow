package password

import (
	"errors"

	"github.com/alexedwards/argon2id"
)

var (
	ErrMismatch    = errors.New("password does not match")
	ErrInvalidHash = errors.New("invalid password hash")
)

type Hasher struct {
	params *argon2id.Params
}

func NewHasher() *Hasher {
	return &Hasher{
		params: argon2id.DefaultParams,
	}
}

func (h *Hasher) Hash(raw string) (string, error) {
	return argon2id.CreateHash(raw, h.params)
}

func (h *Hasher) Compare(raw, hashed string) error {
	match, err := argon2id.ComparePasswordAndHash(raw, hashed)
	if err != nil {
		return ErrInvalidHash
	}

	if !match {
		return ErrMismatch
	}

	return nil
}
