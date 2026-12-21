//go:build integration

// Package testutils prepares PostgreSQL for integration tests: it creates a
// throwaway database, applies the route_generator migrations and drops it
// afterwards. It is built only with the integration tag.
package testutils

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/config"
)

// SetupPostgres creates a throwaway database on the configured PostgreSQL
// server, applies the route_generator migrations and returns a pool for it.
// The database is dropped when the test finishes. The test is skipped when the
// server is not configured or not reachable, so `-tags integration` works
// without infrastructure.
func SetupPostgres(t *testing.T) *pgxpool.Pool {
	t.Helper()

	cfg, err := config.FromEnv()
	if err != nil {
		t.Skipf("integration database is not configured: %v", err)
	}

	ctx := context.Background()
	admin := connectAdmin(t, ctx, cfg)
	databaseName := fmt.Sprintf("tripmate_places_test_%d", time.Now().UnixNano())
	createDatabase(t, ctx, admin, databaseName)
	admin.Close()

	cfg.Database = databaseName
	pool, err := pgxpool.New(ctx, cfg.DSN())
	require.NoError(t, err)
	require.NoError(t, pool.Ping(ctx))
	t.Cleanup(func() {
		pool.Close()
		dropDatabase(t, cfg, databaseName)
	})

	applyMigrations(t, ctx, pool)
	return pool
}

// connectAdmin opens a pool on the maintenance database of the server and
// skips the test when it is unreachable.
func connectAdmin(t *testing.T, ctx context.Context, cfg config.Postgres) *pgxpool.Pool {
	t.Helper()

	adminCfg := cfg
	adminCfg.Database = "postgres"
	admin, err := pgxpool.New(ctx, adminCfg.DSN())
	if err != nil {
		t.Skipf("integration database is not reachable: %v", err)
	}
	if err := admin.Ping(ctx); err != nil {
		t.Skipf("integration database is not reachable: %v", err)
	}
	return admin
}

// createDatabase creates an empty database and fails the test on error.
func createDatabase(t *testing.T, ctx context.Context, admin *pgxpool.Pool, name string) {
	t.Helper()

	identifier := pgx.Identifier{name}.Sanitize()
	_, err := admin.Exec(ctx, "CREATE DATABASE "+identifier)
	require.NoError(t, err)
}

// dropDatabase removes a test database, forcing open connections closed.
func dropDatabase(t *testing.T, cfg config.Postgres, name string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	adminCfg := cfg
	adminCfg.Database = "postgres"
	admin, err := pgxpool.New(ctx, adminCfg.DSN())
	if err != nil {
		t.Errorf("connect to drop database %s: %v", name, err)
		return
	}
	defer admin.Close()

	identifier := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "DROP DATABASE IF EXISTS "+identifier+" WITH (FORCE)"); err != nil {
		t.Errorf("drop database %s: %v", name, err)
	}
}

// applyMigrations runs every route_generator *.up.sql migration in file order
// against pool using the simple protocol, which allows multi-statement files.
func applyMigrations(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()

	paths, err := filepath.Glob(filepath.Join(migrationsDir(t), "*.up.sql"))
	require.NoError(t, err)
	require.NotEmpty(t, paths)
	sort.Strings(paths)

	for _, path := range paths {
		sql, readErr := os.ReadFile(path)
		require.NoError(t, readErr)
		_, execErr := pool.Exec(ctx, string(sql), pgx.QueryExecModeSimpleProtocol)
		require.NoErrorf(t, execErr, "apply migration %s", filepath.Base(path))
	}
}

// migrationsDir locates services/route_generator/migrations next to this
// module at build time.
func migrationsDir(t *testing.T) string {
	t.Helper()

	if fromEnv := os.Getenv("TRIPMATE_MIGRATIONS_DIR"); fromEnv != "" {
		return fromEnv
	}

	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok, "locate the testutils source file")
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "route_generator", "migrations")
}
