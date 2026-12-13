package core_crypto_argon2id

import "github.com/alexedwards/argon2id"

// Argon2IDHash hashes and verifies passwords with Argon2id using fixed cost and
// output parameters.
type Argon2IDHash struct {
	*argon2id.Params
}

// NewArgon2IDHash returns an Argon2id hasher configured with the given memory
// cost, iteration count, parallelism, salt length, and key length. The same
// parameters must be used to hash and verify a password.
func NewArgon2IDHash(
	memory uint32,
	iterations uint32,
	parallelism uint8,
	saltLength uint32,
	keyLength uint32,
) *Argon2IDHash {
	return &Argon2IDHash{
		&argon2id.Params{
			Memory:      memory,
			Iterations:  iterations,
			Parallelism: parallelism,
			SaltLength:  saltLength,
			KeyLength:   keyLength,
		},
	}
}
