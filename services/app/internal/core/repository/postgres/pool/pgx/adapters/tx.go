package core_pgx_pool_adapters

import (
	"context"

	"github.com/jackc/pgx/v5"

	core_postgres_pool "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool"
)

// PgxTx adapts a pgx transaction to the pool Tx interface, translating driver
// errors.
type PgxTx struct {
	pgx.Tx
}

// Commit commits the transaction. The context bounds the operation; the error
// is translated via MapErrors.
func (tx *PgxTx) Commit(ctx context.Context) error {
	return MapErrors(tx.Tx.Commit(ctx))
}

// Rollback aborts the transaction. The context bounds the operation; the error
// is translated via MapErrors.
func (tx *PgxTx) Rollback(ctx context.Context) error {
	return MapErrors(tx.Tx.Rollback(ctx))
}

// Exec runs sql with arguments inside the transaction and returns the command
// tag. Errors are translated via MapErrors.
func (tx *PgxTx) Exec(
	ctx context.Context,
	sql string,
	arguments ...any,
) (core_postgres_pool.CommandTag, error) {
	cmdTag, err := tx.Tx.Exec(ctx, sql, arguments...)
	if err != nil {
		return nil, MapErrors(err)
	}

	return PgxCommandTag{CommandTag: cmdTag}, nil
}

// QueryRow runs sql with args inside the transaction and returns a single row.
// Scan errors on the result are translated via MapErrors.
func (tx *PgxTx) QueryRow(
	ctx context.Context,
	sql string,
	args ...any,
) core_postgres_pool.Row {
	row := tx.Tx.QueryRow(ctx, sql, args...)
	return PgxRow{Row: row}
}

// Query runs sql with args inside the transaction and returns the resulting
// rows. The caller must close them; errors are translated via MapErrors.
func (tx *PgxTx) Query(ctx context.Context, sql string, args ...any) (core_postgres_pool.Rows, error) {
	rows, err := tx.Tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, MapErrors(err)
	}
	return PgxRows{Rows: rows}, nil
}
