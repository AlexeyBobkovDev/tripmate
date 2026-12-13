package core_middleware

import (
	"fmt"
	"strings"

	"github.com/kelseyhightower/envconfig"
)

// CORSConfigToProcess holds the raw comma-separated CORS settings read from the
// environment.
type CORSConfigToProcess struct {
	Origins string `envconfig:"ORIGINS"`
	Methods string `envconfig:"METHODS"`
	Headers string `envconfig:"HEADERS"`
}

// CORSConfig holds the allowed CORS origins, methods, and headers.
type CORSConfig struct {
	Origins []string `envconfig:"ORIGINS"`
	Methods []string `envconfig:"METHODS"`
	Headers []string `envconfig:"HEADERS"`
}

// NewCORSConfig reads CORS_ALLOWED_ORIGINS, CORS_ALLOWED_METHODS, and
// CORS_ALLOWED_HEADERS and splits them on commas. It returns an error when the
// environment cannot be processed.
func NewCORSConfig() (CORSConfig, error) {
	var configToProcess CORSConfigToProcess
	if err := envconfig.Process("CORS_ALLOWED", &configToProcess); err != nil {
		return CORSConfig{}, fmt.Errorf("retrieve CORS_ALLOWED .env variables: %w", err)
	}
	corsConfig := CORSConfig{
		Origins: strings.Split(configToProcess.Origins, ","),
		Methods: strings.Split(configToProcess.Methods, ","),
		Headers: strings.Split(configToProcess.Headers, ","),
	}
	return corsConfig, nil
}

// NewCORSConfigMust behaves like NewCORSConfig but panics on failure. Use it
// only during startup.
func NewCORSConfigMust() CORSConfig {
	config, err := NewCORSConfig()
	if err != nil {
		panic(err)
	}

	return config
}
