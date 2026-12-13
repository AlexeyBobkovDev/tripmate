package core_crypto_argon2id

import "github.com/alexedwards/argon2id"

// Verify reports whether password matches the encoded Argon2id hash, comparing
// them in constant time. It returns an error when hash cannot be parsed.
func (h *Argon2IDHash) Verify(password, hash string) (bool, error) {
	return argon2id.ComparePasswordAndHash(password, hash)
}
