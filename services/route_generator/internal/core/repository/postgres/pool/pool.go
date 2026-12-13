package core_postgres_pool

import (
	"context"
	"time"
)

// Pool is the database handle used by repositories: it runs statements and
// opens transactions.
//
//go:generate mockgen -source=pool.go -destination=mocks/pool.go -package=mocks
type Pool interface {
	// Begin starts a transaction that the caller must commit or roll back.
	Begin(ctx context.Context) (Tx, error)
	// Query runs a statement returning rows that the caller must close.
	Query(ctx context.Context, sql string, args ...any) (Rows, error)
	// Exec runs a statement that returns no rows.
	Exec(ctx context.Context, sql string, arguments ...any) (CommandTag, error)
	// QueryRow runs a statement expected to return at most one row.
	QueryRow(ctx context.Context, sql string, args ...any) Row
	// OpTimeout returns the per-operation timeout, or zero when unset.
	OpTimeout() time.Duration
	// Close releases all pool resources.
	Close()
}

// Rows iterates over a query result and must be closed by the caller.
type Rows interface {
	// Scan copies the current row into dest.
	Scan(dest ...any) error
	// Next advances to the next row and reports whether one is available.
	Next() bool
	// Close releases the result.
	Close()
	// Err returns the first error encountered during iteration.
	Err() error
}

// Row is a single result row.
type Row interface {
	// Scan copies the row into dest.
	Scan(dest ...any) error
}

// CommandTag reports the effect of an executed statement.
type CommandTag interface {
	// RowsAffected returns the number of rows the statement affected.
	RowsAffected() int64
}

// Tx is a database transaction; callers must call Commit or Rollback exactly once.
type Tx interface {
	// Commit applies the transaction.
	Commit(ctx context.Context) error
	// Rollback discards the transaction.
	Rollback(ctx context.Context) error

	// Exec runs a statement inside the transaction.
	Exec(ctx context.Context, sql string, arguments ...any) (commandTag CommandTag, err error)
	// Query runs a statement inside the transaction and returns rows to close.
	Query(ctx context.Context, sql string, args ...any) (Rows, error)
	// QueryRow runs a statement expected to return at most one row.
	QueryRow(ctx context.Context, sql string, args ...any) Row
}
