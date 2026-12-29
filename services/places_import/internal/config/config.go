// Package config loads the PostgreSQL settings of the places importer from
// the environment and renders them as a connection URL. It reads the same
// variables as the route_generator service, so the importer connects to the
// database that owns the places schema.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// defaultPostgresPort is used when no port is configured.
const defaultPostgresPort = 5432

// defaultPostgresOpTimeout bounds one database operation when no timeout is
// configured. It matches the value the other services require.
const defaultPostgresOpTimeout = 15 * time.Second

// Configuration errors wrap these sentinels.
var (
	errInvalidPostgresPort    = errors.New("invalid postgres port")
	errInvalidPostgresTimeout = errors.New("invalid postgres operation timeout")
	errMissingEnvironment     = errors.New("missing required environment variable")
)

// Postgres holds the connection settings shared with route_generator.
type Postgres struct {
	User     string
	Password string
	Host     string
	Database string
	SSLMode  string
	// Port is the PostgreSQL port.
	Port int
	// OpTimeout bounds one database operation; zero disables the bound.
	OpTimeout time.Duration
}

// FromEnv reads the same variables as the route_generator pool:
// POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_DB, POSTGRES_SSLMODE,
// ROUTE_GENERATOR_POSTGRES_HOST and ROUTE_GENERATOR_POSTGRES_PORT. The port
// defaults to 5432. POSTGRES_HOST and POSTGRES_PORT are accepted as fallbacks.
// POSTGRES_OPTIMEOUT bounds one database operation and defaults to 15 seconds.
// It returns an error naming the missing or invalid variable.
func FromEnv() (Postgres, error) {
	user, err := requiredEnv("POSTGRES_USER")
	if err != nil {
		return Postgres{}, err
	}
	password, err := requiredEnv("POSTGRES_PASSWORD")
	if err != nil {
		return Postgres{}, err
	}
	host, err := requiredEnvAny("ROUTE_GENERATOR_POSTGRES_HOST", "POSTGRES_HOST")
	if err != nil {
		return Postgres{}, err
	}
	database, err := requiredEnv("POSTGRES_DB")
	if err != nil {
		return Postgres{}, err
	}
	sslMode, err := requiredEnv("POSTGRES_SSLMODE")
	if err != nil {
		return Postgres{}, err
	}

	port := defaultPostgresPort
	if raw := firstNonEmpty(os.Getenv("ROUTE_GENERATOR_POSTGRES_PORT"), os.Getenv("POSTGRES_PORT")); raw != "" {
		parsed, parseErr := strconv.Atoi(raw)
		if parseErr != nil || parsed < 1 || parsed > 65535 {
			return Postgres{}, fmt.Errorf("%w: %q", errInvalidPostgresPort, raw)
		}
		port = parsed
	}

	opTimeout := defaultPostgresOpTimeout
	if raw := os.Getenv("POSTGRES_OPTIMEOUT"); raw != "" {
		parsed, parseErr := time.ParseDuration(raw)
		if parseErr != nil || parsed <= 0 {
			return Postgres{}, fmt.Errorf("%w: %q", errInvalidPostgresTimeout, raw)
		}
		opTimeout = parsed
	}

	return Postgres{
		User:      user,
		Password:  password,
		Host:      host,
		Database:  database,
		SSLMode:   sslMode,
		Port:      port,
		OpTimeout: opTimeout,
	}, nil
}

// DSN renders the settings as a postgres URL.
func (c Postgres) DSN() string {
	dsn := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   net.JoinHostPort(c.Host, strconv.Itoa(c.Port)),
		Path:   "/" + c.Database,
	}
	if c.SSLMode != "" {
		query := dsn.Query()
		query.Set("sslmode", c.SSLMode)
		dsn.RawQuery = query.Encode()
	}
	return dsn.String()
}

// requiredEnv returns the value of one required environment variable.
func requiredEnv(name string) (string, error) {
	return requiredEnvAny(name)
}

// requiredEnvAny returns the first non-empty value among names.
func requiredEnvAny(names ...string) (string, error) {
	for _, name := range names {
		if value := os.Getenv(name); value != "" {
			return value, nil
		}
	}
	return "", fmt.Errorf("%w: %s", errMissingEnvironment, strings.Join(names, " or "))
}

// firstNonEmpty returns the first non-empty value.
func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
