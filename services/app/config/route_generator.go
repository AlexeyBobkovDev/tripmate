package core_config

import "github.com/kelseyhightower/envconfig"

// RouteGeneratorConfig holds the address of the route generator gRPC service.
type RouteGeneratorConfig struct {
	RouteGeneratorServerToConnect string `envconfig:"SERVER_TO_CONNECT" default:"route-generator:8081"`
}

// NewRouteGeneratorConfig loads the route generator address from
// ROUTE_GENERATOR_SERVER_TO_CONNECT, defaulting to route-generator:8081. It
// returns an error when the environment cannot be parsed.
func NewRouteGeneratorConfig() (RouteGeneratorConfig, error) {
	var config RouteGeneratorConfig
	if err := envconfig.Process("ROUTE_GENERATOR", &config); err != nil {
		return RouteGeneratorConfig{}, err
	}

	return config, nil
}

// NewRouteGeneratorConfigMust behaves like NewRouteGeneratorConfig but panics on
// failure. Use it only during startup.
func NewRouteGeneratorConfigMust() RouteGeneratorConfig {
	config, err := NewRouteGeneratorConfig()
	if err != nil {
		panic(err)
	}

	return config
}
