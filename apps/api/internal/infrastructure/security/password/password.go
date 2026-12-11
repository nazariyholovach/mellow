package password

import (
	"errors"

	"github.com/alexedwards/argon2id"
)

var (
	ErrMismatch    = errors.New("password does not match")
	ErrInvalidHash = errors.New("invalid password hash")
)

func Hash(raw string) (string, error) {
	return argon2id.CreateHash(raw, argon2id.DefaultParams)
}

func Compare(raw, hashed string) error {
	match, err := argon2id.ComparePasswordAndHash(raw, hashed)
	if err != nil {
		return ErrInvalidHash
	}

	if !match {
		return ErrMismatch
	}

	return nil
}
