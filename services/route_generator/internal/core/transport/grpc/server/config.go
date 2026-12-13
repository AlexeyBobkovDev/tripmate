package core_server

import "github.com/kelseyhightower/envconfig"

// Config holds the gRPC server settings loaded from ROUTE_GENERATOR_SERVER_*
// environment variables.
type Config struct {
	Addr string `envconfig:"ADDR" required:"true"`
}

// NewConfig loads the gRPC server configuration from the environment.
func NewConfig() (Config, error) {
	var config Config
	if err := envconfig.Process("ROUTE_GENERATOR_SERVER", &config); err != nil {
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
