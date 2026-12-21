package core_config

import (
	"fmt"
	"os"
	"time"
)

// AppConfig holds process-wide application settings.
type AppConfig struct {
	// TimeZone is installed as time.Local by main before the app starts.
	TimeZone *time.Location
}

// NewAppConfig loads the application time zone from TIME_ZONE, defaulting to UTC.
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

// NewAppConfigMust is like NewAppConfig but panics when the time zone is invalid.
func NewAppConfigMust() AppConfig {
	config, err := NewAppConfig()
	if err != nil {
		panic(err)
	}

	return config
}
