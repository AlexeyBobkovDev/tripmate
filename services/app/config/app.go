package core_config

import (
	"fmt"
	"os"
	"time"
)

// AppConfig holds application-wide settings shared by all services.
type AppConfig struct {
	TimeZone *time.Location
}

// NewAppConfig loads the application time zone from TIME_ZONE, falling back to
// UTC when it is unset. It returns an error if the zone name cannot be resolved.
func NewAppConfig() (AppConfig, error) {
	tz := os.Getenv("TIME_ZONE")
	if tz == "" {
		tz = "UTC"
	}
	zone, err := time.LoadLocation(tz)
	if err != nil {
		return AppConfig{}, fmt.Errorf("load time zone: %s, %w", tz, err)
	}

	return AppConfig{
		TimeZone: zone,
	}, nil
}

// NewAppConfigMust behaves like NewAppConfig but panics on failure. Use it only
// during startup, where an invalid configuration is unrecoverable.
func NewAppConfigMust() AppConfig {
	config, err := NewAppConfig()
	if err != nil {
		panic(err)
	}

	return config
}
