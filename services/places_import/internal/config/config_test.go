package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setEnv fills a complete PostgreSQL environment for one test.
func setEnv(t *testing.T) {
	t.Helper()

	t.Setenv("POSTGRES_USER", "tripmate")
	t.Setenv("POSTGRES_PASSWORD", "p@ss:word/1")
	t.Setenv("POSTGRES_DB", "tripmate")
	t.Setenv("POSTGRES_SSLMODE", "disable")
	t.Setenv("ROUTE_GENERATOR_POSTGRES_HOST", "db")
	t.Setenv("ROUTE_GENERATOR_POSTGRES_PORT", "5433")
	t.Setenv("POSTGRES_HOST", "")
	t.Setenv("POSTGRES_PORT", "")
	t.Setenv("POSTGRES_OPTIMEOUT", "")
}

func TestFromEnv_ReadsRouteGeneratorVariables(t *testing.T) {
	setEnv(t)

	cfg, err := FromEnv()

	require.NoError(t, err)
	assert.Equal(t, Postgres{
		User:      "tripmate",
		Password:  "p@ss:word/1",
		Host:      "db",
		Database:  "tripmate",
		SSLMode:   "disable",
		Port:      5433,
		OpTimeout: defaultPostgresOpTimeout,
	}, cfg)
}

func TestFromEnv_ReadsTheOperationTimeout(t *testing.T) {
	setEnv(t)
	t.Setenv("POSTGRES_OPTIMEOUT", "5s")

	cfg, err := FromEnv()

	require.NoError(t, err)
	assert.Equal(t, 5*time.Second, cfg.OpTimeout)
}

func TestFromEnv_RejectsAnInvalidOperationTimeout(t *testing.T) {
	for _, value := range []string{"not-a-duration", "0s", "-1s"} {
		t.Run(value, func(t *testing.T) {
			setEnv(t)
			t.Setenv("POSTGRES_OPTIMEOUT", value)

			_, err := FromEnv()

			require.ErrorIs(t, err, errInvalidPostgresTimeout)
		})
	}
}

func TestFromEnv_FallsBackToPostgresHostAndPort(t *testing.T) {
	setEnv(t)
	t.Setenv("ROUTE_GENERATOR_POSTGRES_HOST", "")
	t.Setenv("ROUTE_GENERATOR_POSTGRES_PORT", "")
	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_PORT", "6543")

	cfg, err := FromEnv()

	require.NoError(t, err)
	assert.Equal(t, "localhost", cfg.Host)
	assert.Equal(t, 6543, cfg.Port)
}

func TestFromEnv_DefaultsThePort(t *testing.T) {
	setEnv(t)
	t.Setenv("ROUTE_GENERATOR_POSTGRES_PORT", "")
	t.Setenv("POSTGRES_PORT", "")

	cfg, err := FromEnv()

	require.NoError(t, err)
	assert.Equal(t, defaultPostgresPort, cfg.Port)
}

func TestFromEnv_RequiresEveryVariable(t *testing.T) {
	for _, name := range []string{
		"POSTGRES_USER",
		"POSTGRES_PASSWORD",
		"POSTGRES_DB",
		"POSTGRES_SSLMODE",
		"ROUTE_GENERATOR_POSTGRES_HOST",
	} {
		t.Run(name, func(t *testing.T) {
			setEnv(t)
			t.Setenv(name, "")

			_, err := FromEnv()

			require.ErrorIs(t, err, errMissingEnvironment)
		})
	}
}

func TestFromEnv_RejectsAnInvalidPort(t *testing.T) {
	for _, value := range []string{"not-a-number", "0", "70000"} {
		t.Run(value, func(t *testing.T) {
			setEnv(t)
			t.Setenv("ROUTE_GENERATOR_POSTGRES_PORT", value)

			_, err := FromEnv()

			require.ErrorIs(t, err, errInvalidPostgresPort)
		})
	}
}

func TestDSN_EscapesCredentials(t *testing.T) {
	t.Parallel()

	cfg := Postgres{
		User:     "tripmate",
		Password: "p@ss:word/1",
		Host:     "db",
		Database: "tripmate",
		SSLMode:  "disable",
		Port:     5433,
	}

	assert.Equal(t, "postgres://tripmate:p%40ss%3Aword%2F1@db:5433/tripmate?sslmode=disable", cfg.DSN())
}

func TestDSN_BracketsAnIPv6Host(t *testing.T) {
	t.Parallel()

	cfg := Postgres{
		User:     "tripmate",
		Password: "secret",
		Host:     "::1",
		Database: "tripmate",
		SSLMode:  "disable",
		Port:     5432,
	}

	assert.Equal(t, "postgres://tripmate:secret@[::1]:5432/tripmate?sslmode=disable", cfg.DSN())
}
