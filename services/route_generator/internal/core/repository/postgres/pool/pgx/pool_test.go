package core_pgx_pool

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func TestWithOperationTimeout(t *testing.T) {
	for _, tt := range []struct {
		name    string
		timeout time.Duration
	}{
		{name: "positive timeout", timeout: 15 * time.Second},
		{name: "zero timeout is stored as-is", timeout: 0},
		{name: "negative timeout is stored as-is", timeout: -time.Second},
	} {
		t.Run(tt.name, func(t *testing.T) {
			pool := &Pool{}

			WithOperationTimeout(tt.timeout)(pool)

			require.Equal(t, tt.timeout, pool.OpTimeout())
		})
	}
}

func TestNewPool_ConfigurationErrors(t *testing.T) {
	t.Run("nil option is rejected", func(t *testing.T) {
		pool, err := NewPool(context.Background(), "postgres://user:pass@localhost:5432/db", nil)

		require.Error(t, err)
		require.Nil(t, pool)
		require.ErrorContains(t, err, "option must not be nil")
	})

	t.Run("invalid config type panics", func(t *testing.T) {
		require.Panics(t, func() {
			_, _ = NewPool(context.Background(), 42)
		})
	})

	t.Run("nil option is rejected before the config type is inspected", func(t *testing.T) {
		pool, err := NewPool(context.Background(), 42, nil)

		require.Error(t, err)
		require.Nil(t, pool)
		require.ErrorContains(t, err, "option must not be nil")
	})

	t.Run("malformed DSN returns a parse error", func(t *testing.T) {
		pool, err := NewPool(context.Background(), "postgres://user:%zz@localhost:5432/db")

		require.Error(t, err)
		require.Nil(t, pool)
		require.ErrorContains(t, err, "parse postgres config")
	})

	t.Run("unreachable database returns a connection error", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		pool, err := NewPool(
			ctx,
			"postgres://user:pass@127.0.0.1:1/db?sslmode=disable&connect_timeout=1",
		)

		require.Error(t, err)
		require.Nil(t, pool)
		require.ErrorContains(t, err, "connect to postgres pool")
	})
}

func TestPool_OperationErrorsAreMapped(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// pgxpool.New is lazy: it does not connect until the first operation.
	// Pointing it at a closed port exercises the error paths of the wrapper
	// methods without requiring a running PostgreSQL instance.
	rawPool, err := pgxpool.New(
		ctx,
		"postgres://user:pass@127.0.0.1:1/db?sslmode=disable&connect_timeout=1",
	)
	require.NoError(t, err)
	t.Cleanup(rawPool.Close)

	pool := &Pool{Pool: rawPool}

	t.Run("Exec returns a mapped error", func(t *testing.T) {
		tag, err := pool.Exec(ctx, "SELECT 1")

		require.Error(t, err)
		require.Nil(t, tag)
	})

	t.Run("Query returns a mapped error", func(t *testing.T) {
		rows, err := pool.Query(ctx, "SELECT 1")

		require.Error(t, err)
		require.Nil(t, rows)
	})

	t.Run("Begin returns a mapped error", func(t *testing.T) {
		tx, err := pool.Begin(ctx)

		require.Error(t, err)
		require.Nil(t, tx)
	})

	t.Run("QueryRow defers the error to Scan", func(t *testing.T) {
		row := pool.QueryRow(ctx, "SELECT 1")

		require.NotNil(t, row)
		require.Error(t, row.Scan())
	})
}

func TestNewPool_ConfigStructBuildsDSN(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	config := Config{
		User:      "user",
		Password:  "pass",
		Host:      "127.0.0.1",
		Port:      1,
		DB:        "db",
		SSLMode:   "disable",
		OpTimeout: time.Second,
	}

	pool, err := NewPool(ctx, config)

	require.Error(t, err)
	require.Nil(t, pool)
	require.ErrorContains(t, err, "connect to postgres pool")
}
