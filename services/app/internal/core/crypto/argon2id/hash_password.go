package core_crypto_argon2id

import (
	"github.com/alexedwards/argon2id"
)

// Hash returns an Argon2id hash of password in the standard encoded form. It
// returns an error only if a random salt cannot be generated.
func (h *Argon2IDHash) Hash(password string) (string, error) {
	params := &argon2id.Params{
		Memory:      h.Memory,
		Iterations:  h.Iterations,
		Parallelism: h.Parallelism,
		SaltLength:  h.SaltLength,
		KeyLength:   h.KeyLength,
	}
	return argon2id.CreateHash(password, params)
}
