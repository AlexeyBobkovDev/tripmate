package core_pgx_pool

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	core_postgres_pool "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/repository/postgres/pool"
	core_pgx_pool_adapters "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/repository/postgres/pool/pgx/adapters"
)

var errNilOption = errors.New("new postgres pool: option must not be nil")

// Pool adapts *pgxpool.Pool to core_postgres_pool.Pool and maps driver errors
// to project sentinel errors.
type Pool struct {
	*pgxpool.Pool
	opTimeout time.Duration
}

// Exec runs a statement and maps pgx errors to project sentinel errors.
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

// QueryRow returns a single row whose Scan maps pgx errors.
func (p *Pool) QueryRow(
	ctx context.Context,
	sql string,
	args ...any,
) core_postgres_pool.Row {
	row := p.Pool.QueryRow(ctx, sql, args...)
	return core_pgx_pool_adapters.PgxRow{Row: row}
}

// Query returns rows and maps pgx errors; the caller must close the rows.
func (p *Pool) Query(ctx context.Context, sql string, args ...any) (core_postgres_pool.Rows, error) {
	rows, err := p.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, core_pgx_pool_adapters.MapErrors(err)
	}
	return core_pgx_pool_adapters.PgxRows{Rows: rows}, nil
}

// Begin starts a transaction with default options and maps pgx errors.
func (p *Pool) Begin(ctx context.Context) (core_postgres_pool.Tx, error) {
	tx, err := p.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, core_pgx_pool_adapters.MapErrors(err)
	}
	return &core_pgx_pool_adapters.PgxTx{Tx: tx}, nil
}

// Option customizes a Pool at construction.
type Option func(*Pool)

// WithOperationTimeout sets the per-operation timeout reported by OpTimeout.
func WithOperationTimeout(opTimeout time.Duration) Option {
	return func(p *Pool) {
		p.opTimeout = opTimeout
	}
}

// NewPool connects a pgx pool using either a DSN string or a Config, pings it
// and registers the route_generator enum types. It panics when cfg has any other
// type and returns errNilOption when an option is nil.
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

	poolCfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		dataTypes, loadErr := conn.LoadTypes(
			ctx,
			[]string{
				"route_generator.place_category",
				"route_generator._place_category",
				"route_generator.place_interest",
				"route_generator._place_interest",
			},
		)
		if loadErr != nil {
			return fmt.Errorf("load PostgreSQL enum types: %w", loadErr)
		}
		conn.TypeMap().RegisterTypes(dataTypes)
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

// OpTimeout returns the configured per-operation timeout, or zero when unset.
func (p *Pool) OpTimeout() time.Duration {
	return p.opTimeout
}
