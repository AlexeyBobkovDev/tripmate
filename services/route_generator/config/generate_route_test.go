package core_config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNewAppConfig(t *testing.T) {
	t.Run("defaults to UTC when the variable is empty", func(t *testing.T) {
		t.Setenv("TIME_ZONE", "")

		config, err := NewAppConfig()

		require.NoError(t, err)
		require.Equal(t, time.UTC, config.TimeZone)
	})

	t.Run("loads an explicit time zone", func(t *testing.T) {
		t.Setenv("TIME_ZONE", "Europe/Moscow")

		config, err := NewAppConfig()

		require.NoError(t, err)
		require.NotNil(t, config.TimeZone)
		require.Equal(t, "Europe/Moscow", config.TimeZone.String())
	})

	t.Run("invalid time zone returns a wrapped error", func(t *testing.T) {
		t.Setenv("TIME_ZONE", "Mars/Olympus")

		config, err := NewAppConfig()

		require.Error(t, err)
		require.Equal(t, AppConfig{}, config)
		require.ErrorContains(t, err, "load time zone")
		require.ErrorContains(t, err, "Mars/Olympus")
	})
}

func TestNewAppConfigMust(t *testing.T) {
	t.Run("returns the parsed config", func(t *testing.T) {
		t.Setenv("TIME_ZONE", "Europe/Moscow")

		config := NewAppConfigMust()

		require.Equal(t, "Europe/Moscow", config.TimeZone.String())
	})

	t.Run("panics on an invalid time zone", func(t *testing.T) {
		t.Setenv("TIME_ZONE", "Mars/Olympus")

		require.Panics(t, func() {
			NewAppConfigMust()
		})
	})
}
