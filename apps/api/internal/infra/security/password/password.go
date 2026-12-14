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
		// OWASP minimum for argon2id. Going lower weakens protection against a database leak.
		// Memory is spent per login, so raising it limits how many logins the server can run at once.
		//
		// Measured against argon2id.DefaultParams on an 8-core Apple M3 (2026-12-14):
		//
		//   params                       time per login   memory per login   CPU per login
		//   default (64 MiB, t=1, p=8)   11.8 ms          64 MiB             ~94 core-ms
		//   these   (19 MiB, t=2, p=1)   19.0 ms          19 MiB             19 core-ms
		//
		// One login is a bit slower, but under load the server handles about 5x more logins.
		params: &argon2id.Params{
			Memory:      19 * 1024,
			Iterations:  2,
			Parallelism: 1,
			SaltLength:  16,
			KeyLength:   32,
		},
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
