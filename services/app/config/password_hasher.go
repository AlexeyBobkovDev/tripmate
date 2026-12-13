package core_config

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

// PasswordHasherConfig holds the Argon2id parameters read from PASSWORDHASHER_*
// environment variables.
type PasswordHasherConfig struct {
	Memory      uint32 `envconfig:"MEMORY"       required:"true"`
	Iterations  uint32 `envconfig:"ITERATIONS"   required:"true"`
	Parallelism uint8  `envconfig:"PARALLELISM"  required:"true"`
	SaltLength  uint32 `envconfig:"SALT_LENGTH"  required:"true"`
	KeyLength   uint32 `envconfig:"KEY_LENGTH"   required:"true"`
}

// NewPasswordHasherConfig reads the Argon2id hashing parameters from the
// environment. It returns an error when a required variable is missing or has an
// invalid value.
func NewPasswordHasherConfig() (PasswordHasherConfig, error) {
	var config PasswordHasherConfig
	if err := envconfig.Process("PASSWORDHASHER", &config); err != nil {
		return PasswordHasherConfig{}, fmt.Errorf("failed to get config variables for password hasher: %w", err)
	}

	return config, nil
}

// NewPasswordHasherConfigMust behaves like NewPasswordHasherConfig but panics on
// failure. Use it only during startup.
func NewPasswordHasherConfigMust() PasswordHasherConfig {
	config, err := NewPasswordHasherConfig()
	if err != nil {
		panic(err)
	}

	return config
}
