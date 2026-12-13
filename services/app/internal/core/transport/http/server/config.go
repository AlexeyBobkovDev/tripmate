package core_server

import "github.com/kelseyhightower/envconfig"

// Config holds the HTTP server listen address.
type Config struct {
	Addr string `envconfig:"ADDR" required:"true"`
}

// NewConfig reads APP_SERVER_ADDR from the environment. It returns an error
// when the variable is missing.
func NewConfig() (Config, error) {
	var config Config
	if err := envconfig.Process("APP_SERVER", &config); err != nil {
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
