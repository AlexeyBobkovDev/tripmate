package core_pgx_pool

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	core_postgres_pool "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool"
	core_pgx_pool_adapters "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/pgx/adapters"
)

var errNilOption = errors.New("new postgres pool: option must not be nil")

// Pool wraps a pgxpool.Pool and implements the repository pool interfaces with
// translated errors and a configurable operation timeout.
type Pool struct {
	*pgxpool.Pool
	opTimeout time.Duration
}

// Exec runs sql with arguments and returns the command tag. The context bounds
// the operation; errors are translated via MapErrors.
func (p *Pool) Exec(
	ctx context.Context,
	sql string,
	arguments ...any,
) (core_postgres_pool.CommandTag, error) {
	cmdTag, err := p.Pool.Exec(ctx, sql, arguments...)
	if err != nil {
		return nil, core_pgx_pool_adapters.MapErrors(err)
	}
	return core_pgx_pool_adapters.PgxCommandTag{CommandTag: cmdTag}, nil
}

// QueryRow runs sql with args and returns a single row. Scan errors on the
// result are translated via MapErrors.
func (p *Pool) QueryRow(
	ctx context.Context,
	sql string,
	args ...any,
) core_postgres_pool.Row {
	row := p.Pool.QueryRow(ctx, sql, args...)
	return core_pgx_pool_adapters.PgxRow{Row: row}
}

// Query runs sql with args and returns the resulting rows. The caller must
// close them; errors are translated via MapErrors.
func (p *Pool) Query(ctx context.Context, sql string, args ...any) (core_postgres_pool.Rows, error) {
	rows, err := p.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, core_pgx_pool_adapters.MapErrors(err)
	}
	return core_pgx_pool_adapters.PgxRows{Rows: rows}, nil
}

// Begin starts a transaction. The caller must commit or roll it back; errors
// are translated via MapErrors.
func (p *Pool) Begin(ctx context.Context) (core_postgres_pool.Tx, error) {
	tx, err := p.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, core_pgx_pool_adapters.MapErrors(err)
	}
	return &core_pgx_pool_adapters.PgxTx{Tx: tx}, nil
}

// Option configures a Pool during construction.
type Option func(*Pool)

// WithOperationTimeout sets the default timeout returned by OpTimeout.
func WithOperationTimeout(opTimeout time.Duration) Option {
	return func(p *Pool) {
		p.opTimeout = opTimeout
	}
}

// NewPool creates a pgx pool from a connection string or Config, verifies
// connectivity, and applies opts. The ctx bounds pool creation and the initial
// ping. It panics when cfg is neither a string nor a Config.
func NewPool(ctx context.Context, cfg any, opts ...Option) (*Pool, error) {
	for _, opt := range opts {
		if opt == nil {
			return nil, errNilOption
		}
	}

	var (
		connUrl   string
		opTimeout *time.Duration
	)

	switch cfg := cfg.(type) {
	case string:
		connUrl = cfg
	case Config:
		connUrl = cfg.BuildDSN()
		opTimeout = &cfg.OpTimeout
	default:
		panic("invalid pool config type")
	}

	poolCfg, err := pgxpool.ParseConfig(connUrl)
	if err != nil {
		return nil, fmt.Errorf("parse postgres config: %w", err)
	}
	poolCfg.HealthCheckPeriod = time.Minute
	poolCfg.MaxConns = 50
	poolCfg.MinConns = 10
	poolCfg.MaxConnIdleTime = 10 * time.Minute
	poolCfg.MaxConnLifetime = time.Hour

	poolCfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		types, errLoadTypes := c.LoadTypes(
			ctx,
			[]string{
				"app.place_interest",
				"app._place_interest",
				"app.place_category",
				"app._place_category",
			},
		)
		if errLoadTypes != nil {
			return fmt.Errorf("load PostgreSQL enum types: %w", errLoadTypes)
		}

		c.TypeMap().RegisterTypes(types)

		return nil
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to postgres pool: %w", err)
	}

	poolWithTimeout := &Pool{
		Pool: pool,
	}

	if opTimeout != nil {
		poolWithTimeout.opTimeout = *opTimeout
	}

	for _, opt := range opts {
		opt(poolWithTimeout)
	}

	return poolWithTimeout, nil
}

// OpTimeout returns the configured operation timeout, or zero when unset.
func (p *Pool) OpTimeout() time.Duration {
	return p.opTimeout
}
