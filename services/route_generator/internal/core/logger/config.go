package core_logger

import (
	"github.com/kelseyhightower/envconfig"
)

// Config holds the logger settings loaded from LOGGER_* environment variables.
type Config struct {
	Level  string `envconfig:"LEVEL" default:"DEBUG"`
	Folder string `envconfig:"FOLDER" required:"true"`
}

// NewConfig loads the logger configuration from the environment.
func NewConfig() (Config, error) {
	var config Config
	if err := envconfig.Process("LOGGER", &config); err != nil {
		return Config{}, err
	}
	return config, nil
}

// NewConfigMust is like NewConfig but panics when the configuration is invalid.
func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		panic(err)
	}

	return config
}
