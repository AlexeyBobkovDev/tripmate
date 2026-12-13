package core_logger

import (
	"github.com/kelseyhightower/envconfig"
)

// Config holds the logger's verbosity level and output folder.
type Config struct {
	Level  string `envconfig:"LEVEL" default:"DEBUG"`
	Folder string `envconfig:"FOLDER" required:"true"`
}

// NewConfig reads LOGGER_LEVEL and LOGGER_FOLDER from the environment. It
// returns an error when the required folder is missing or the level is invalid.
func NewConfig() (Config, error) {
	var config Config
	if err := envconfig.Process("LOGGER", &config); err != nil {
		return Config{}, err
	}
	return config, nil
}

// NewConfigMust behaves like NewConfig but panics on failure. Use it only
// during startup.
func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		panic(err)
	}

	return config
}
