package core_pgx_pool

import (
	"fmt"
	"net/url"
	"time"

	"github.com/kelseyhightower/envconfig"
)

// Config holds the PostgreSQL connection settings loaded from POSTGRES_*
// environment variables.
type Config struct {
	User      string        `envconfig:"USER" required:"true"`
	Password  string        `envconfig:"PASSWORD" required:"true"`
	Host      string        `envconfig:"ROUTE_GENERATOR_POSTGRES_HOST" required:"true"`
	DB        string        `envconfig:"DB" required:"true"`
	SSLMode   string        `envconfig:"SSLMODE" required:"true"`
	Port      int           `envconfig:"ROUTE_GENERATOR_POSTGRES_PORT" default:"5432"`
	OpTimeout time.Duration `envconfig:"OPTIMEOUT" required:"true"` // bounds each database operation
}

// BuildDSN renders the configuration as a postgres URL, including sslmode when set.
func (cfg Config) BuildDSN() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.User, cfg.Password),
		Host:   fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Path:   "/" + cfg.DB,
	}

	if cfg.SSLMode != "" {
		q := u.Query()
		q.Set("sslmode", cfg.SSLMode)
		u.RawQuery = q.Encode()
	}
	return u.String()
}

// NewConfig loads the PostgreSQL configuration from the environment.
func NewConfig() (Config, error) {
	var config Config
	if err := envconfig.Process("POSTGRES", &config); err != nil {
		return Config{}, fmt.Errorf("failed to load postgres config environment variables: %w", err)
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
