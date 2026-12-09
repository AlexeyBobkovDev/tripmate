package core_pgx_pool

import (
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func unsetEnv(key string) error {
	return os.Unsetenv(key)
}

func setValidPostgresEnv(t *testing.T) {
	t.Helper()

	t.Setenv("POSTGRES_USER", "tripmate")
	t.Setenv("POSTGRES_PASSWORD", "secret")
	t.Setenv("POSTGRES_ROUTE_GENERATOR_POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_ROUTE_GENERATOR_POSTGRES_PORT", "5432")
	t.Setenv("POSTGRES_DB", "route_generator")
	t.Setenv("POSTGRES_SSLMODE", "disable")
	t.Setenv("POSTGRES_OPTIMEOUT", "5s")
}

func TestBuildDSN(t *testing.T) {
	t.Run("includes sslmode when set", func(t *testing.T) {
		cfg := Config{
			User:     "tripmate",
			Password: "secret",
			Host:     "localhost",
			Port:     5432,
			DB:       "route_generator",
			SSLMode:  "disable",
		}

		parsed, err := url.Parse(cfg.BuildDSN())
		require.NoError(t, err)

		require.Equal(t, "postgres", parsed.Scheme)
		require.Equal(t, "localhost:5432", parsed.Host)
		require.Equal(t, "tripmate", parsed.User.Username())
		password, hasPassword := parsed.User.Password()
		require.True(t, hasPassword)
		require.Equal(t, "secret", password)
		require.Equal(t, "/route_generator", parsed.Path)

		query := parsed.Query()
		require.Equal(t, "disable", query.Get("sslmode"))
	})

	t.Run("omits sslmode when empty", func(t *testing.T) {
		cfg := Config{
			User:     "tripmate",
			Password: "secret",
			Host:     "localhost",
			Port:     5432,
			DB:       "route_generator",
		}

		parsed, err := url.Parse(cfg.BuildDSN())
		require.NoError(t, err)
		require.Empty(t, parsed.RawQuery)
	})

	t.Run("escapes credentials and database name", func(t *testing.T) {
		cfg := Config{
			User:     "user name",
			Password: "p@ss:word/with?chars",
			Host:     "db.internal",
			Port:     6543,
			DB:       "my database",
			SSLMode:  "require",
		}

		dsn := cfg.BuildDSN()
		parsed, err := url.Parse(dsn)
		require.NoError(t, err)

		password, hasPassword := parsed.User.Password()
		require.True(t, hasPassword)
		require.Equal(t, cfg.Password, password)
		require.Equal(t, cfg.User, parsed.User.Username())
		require.Equal(t, "db.internal:6543", parsed.Host)
		require.Equal(t, "/my database", parsed.Path)
	})
}

func TestNewConfig(t *testing.T) {
	t.Run("reads all values from the environment", func(t *testing.T) {
		setValidPostgresEnv(t)

		config, err := NewConfig()

		require.NoError(t, err)
		require.Equal(t, "tripmate", config.User)
		require.Equal(t, "secret", config.Password)
		require.Equal(t, "localhost", config.Host)
		require.Equal(t, 5432, config.Port)
		require.Equal(t, "route_generator", config.DB)
		require.Equal(t, "disable", config.SSLMode)
		require.Equal(t, 5*time.Second, config.OpTimeout)
	})

	t.Run("port defaults to 5432", func(t *testing.T) {
		setValidPostgresEnv(t)
		require.NoError(t, unsetEnv("POSTGRES_ROUTE_GENERATOR_POSTGRES_PORT"))

		config, err := NewConfig()

		require.NoError(t, err)
		require.Equal(t, 5432, config.Port)
	})

	t.Run("missing required value returns an error", func(t *testing.T) {
		setValidPostgresEnv(t)
		// POSTGRES_PASSWORD has no fallback environment variable, unlike
		// POSTGRES_USER which falls back to USER.
		require.NoError(t, unsetEnv("POSTGRES_PASSWORD"))

		config, err := NewConfig()

		require.Error(t, err)
		require.Equal(t, Config{}, config)
		require.ErrorContains(t, err, "failed to load postgres config environment variables")
	})

	t.Run("invalid duration returns an error", func(t *testing.T) {
		setValidPostgresEnv(t)
		t.Setenv("POSTGRES_OPTIMEOUT", "not-a-duration")

		_, err := NewConfig()

		require.Error(t, err)
		require.ErrorContains(t, err, "failed to load postgres config environment variables")
	})
}

func TestNewConfigMust(t *testing.T) {
	t.Run("returns config when valid", func(t *testing.T) {
		setValidPostgresEnv(t)

		config := NewConfigMust()

		require.Equal(t, "tripmate", config.User)
	})

	t.Run("panics when invalid", func(t *testing.T) {
		setValidPostgresEnv(t)
		require.NoError(t, unsetEnv("POSTGRES_PASSWORD"))

		require.Panics(t, func() {
			NewConfigMust()
		})
	})
}
