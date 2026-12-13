package core_pgx_pool

import (
	"fmt"
	"net/url"
	"time"

	"github.com/kelseyhightower/envconfig"
)

// Config holds PostgreSQL connection settings read from POSTGRES_*
// environment variables.
type Config struct {
	User      string        `envconfig:"USER" required:"true"`
	Password  string        `envconfig:"PASSWORD" required:"true"`
	Host      string        `envconfig:"APP_POSTGRES_HOST" required:"true"`
	DB        string        `envconfig:"DB" required:"true"`
	SSLMode   string        `envconfig:"SSLMODE" required:"true"`
	Port      int           `envconfig:"APP_POSTGRES_PORT" default:"5432"`
	OpTimeout time.Duration `envconfig:"OPTIMEOUT" required:"true"`
}

// BuildDSN renders the configuration as a postgres:// connection URL.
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

// NewConfig reads the PostgreSQL settings from the environment. It returns an
// error when a required variable is missing or malformed.
func NewConfig() (Config, error) {
	var config Config
	if err := envconfig.Process("POSTGRES", &config); err != nil {
		return Config{}, fmt.Errorf("load postgres config from environment: %w", err)
	}
	return config, nil
}

// NewConfigMust behaves like NewConfig but panics on failure. Use it only
// during startup.
func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		panic(err)
	}
	return config
}
