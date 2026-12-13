package core_middleware

import (
	"errors"
	"time"

	"github.com/kelseyhightower/envconfig"
)

var (
	errInvalidMaxReqAmount = errors.New("max requests amount must be greater than 0")
	errInvalidWindowSize   = errors.New("window size must be greater than 0")
)

// Config holds the rate limiter's request budget and window size.
type Config struct {
	MaxReqAmount int           `envconfig:"MAX_REQUESTS_AMOUNT" required:"true" validate:"gt=0"`
	WindowSize   time.Duration `envconfig:"WINDOW_SIZE" required:"true" validate:"gt=0"`
}

// NewConfig reads MAX_REQUESTS_AMOUNT and WINDOW_SIZE from the environment and
// checks that both are positive.
func NewConfig() (Config, error) {
	var config Config
	if err := envconfig.Process("", &config); err != nil {
		return Config{}, err
	}
	if config.MaxReqAmount <= 0 {
		return Config{}, errInvalidMaxReqAmount
	}
	if config.WindowSize <= 0 {
		return Config{}, errInvalidWindowSize
	}

	return config, nil
}

// NewConfigMust behaves like NewConfig but panics on failure. Use it only
// during startup.
func NewConfigMust() Config {
	cfg, err := NewConfig()
	if err != nil {
		panic(err)
	}
	return cfg
}
