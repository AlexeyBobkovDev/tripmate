package core_crypto_argon2id_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	core_crypto_argon2id "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/crypto/argon2id"
)

// newTestHasher builds a hasher with the package test parameters.
func newTestHasher() *core_crypto_argon2id.Argon2IDHash {
	return core_crypto_argon2id.NewArgon2IDHash(
		memoryKiB,
		iterations,
		parallelism,
		saltLen,
		keyLen,
	)
}

func TestHash(t *testing.T) {
	tests := []struct {
		name     string
		password string
	}{
		{name: "default password", password: password},
		{name: "empty password", password: ""},
		{name: "very long password", password: strings.Repeat("a", 10000)},
		{name: "special characters", password: "P@ssw0rd!@#$%^&*()_+-={}[]|:;'<>,.?/"},
		{name: "unicode password", password: "密码123пароль"},
	}

	hasher := newTestHasher()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			passwordHash, err := hasher.Hash(tt.password)
			require.NoError(t, err)
			require.NotEmpty(t, passwordHash)
		})
	}
}

func TestHash_SamePasswordDifferentHash(t *testing.T) {
	hasher := newTestHasher()

	hash1, err := hasher.Hash(password)
	require.NoError(t, err)

	hash2, err := hasher.Hash(password)
	require.NoError(t, err)

	require.NotEqual(t, hash1, hash2, "expected different hashes for the same password (different salts)")
}
