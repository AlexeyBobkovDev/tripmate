package core_postgres_pool

import (
	"context"
	"time"
)

// Pool is the database abstraction used by repositories. Its results translate
// driver errors into the service's sentinel errors.
//
//go:generate mockgen -source=pool.go -destination=mocks/pool.go -package=mocks
type Pool interface {
	Begin(ctx context.Context) (Tx, error)
	Query(ctx context.Context, sql string, args ...any) (Rows, error)
	Exec(ctx context.Context, sql string, arguments ...any) (CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) Row
	OpTimeout() time.Duration
	Close()
}

// Rows iterates over a query result. Close must be called when iteration ends.
type Rows interface {
	Scan(dest ...any) error
	Next() bool
	Close()
	Err() error
}

// Row is a single result row.
type Row interface {
	Scan(dest ...any) error
}

// CommandTag reports how many rows a statement affected.
type CommandTag interface {
	RowsAffected() int64
}

// Tx is a database transaction. Callers must Commit or Rollback it.
type Tx interface {
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error

	Exec(ctx context.Context, sql string, arguments ...any) (commandTag CommandTag, err error)
	Query(ctx context.Context, sql string, args ...any) (Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) Row
}
