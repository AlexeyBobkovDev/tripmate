package core_pgx_pool_adapters

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	core_postgres_pool_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/errors"
	pool_mocks "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/mocks"
)

func TestMapErrors(t *testing.T) {
	uniqueViolation := &pgconn.PgError{Code: "23505", Message: "duplicate key"}
	foreignKeyViolation := &pgconn.PgError{Code: "23503", Message: "foreign key"}
	checkViolation := &pgconn.PgError{Code: "23514", Message: "check constraint"}

	tests := []struct {
		name     string
		err      error
		contains []error
	}{
		{name: "nil stays nil", err: nil},
		{
			name:     "no rows",
			err:      pgx.ErrNoRows,
			contains: []error{core_postgres_pool_errors.ErrNoRows},
		},
		{
			name:     "wrapped no rows",
			err:      fmt.Errorf("scan: %w", pgx.ErrNoRows),
			contains: []error{core_postgres_pool_errors.ErrNoRows},
		},
		{
			name:     "unique violation becomes conflict",
			err:      uniqueViolation,
			contains: []error{core_errors.ErrConflict},
		},
		{
			name:     "foreign key violation",
			err:      foreignKeyViolation,
			contains: []error{core_postgres_pool_errors.ErrViolatedForeignKey},
		},
		{
			name:     "unknown pg error code",
			err:      checkViolation,
			contains: []error{core_postgres_pool_errors.ErrUnknown},
		},
		{
			name:     "plain error",
			err:      errors.New("connection reset"),
			contains: []error{core_postgres_pool_errors.ErrUnknown},
		},
		{
			name:     "wrapped pg error loses its cause",
			err:      fmt.Errorf("exec: %w", uniqueViolation),
			contains: []error{core_errors.ErrConflict},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mapped := MapErrors(tt.err)

			if tt.err == nil {
				require.NoError(t, mapped)
				return
			}

			require.Error(t, mapped)
			for _, target := range tt.contains {
				require.ErrorIs(t, mapped, target)
			}
		})
	}
}

func TestMapErrors_PgErrorCauseIsDiscarded(t *testing.T) {
	// BUG: MapErrors formats the original error with %v instead of %w, so the
	// *pgconn.PgError is not in the returned chain: callers cannot use
	// errors.As to read the SQLSTATE code or constraint name.
	pgErr := &pgconn.PgError{Code: "23505", ConstraintName: "trips_pkey"}
	mapped := MapErrors(fmt.Errorf("exec: %w", pgErr))

	var recovered *pgconn.PgError
	require.NotErrorAs(t, mapped, &recovered, "the original PgError should stay unwrapped in the chain but is dropped")
}

func TestPgxRowScan(t *testing.T) {
	t.Run("maps no rows", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		mockRow := pool_mocks.NewMockRow(ctrl)
		mockRow.EXPECT().Scan(gomock.Any()).Return(pgx.ErrNoRows)

		row := PgxRow{Row: mockRow}

		err := row.Scan(new(string))

		require.ErrorIs(t, err, core_postgres_pool_errors.ErrNoRows)
	})

	t.Run("maps unique violation to conflict", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		mockRow := pool_mocks.NewMockRow(ctrl)
		mockRow.EXPECT().Scan(gomock.Any()).Return(&pgconn.PgError{Code: "23505"})

		row := PgxRow{Row: mockRow}

		err := row.Scan(new(string))

		require.ErrorIs(t, err, core_errors.ErrConflict)
	})

	t.Run("success passes through", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		mockRow := pool_mocks.NewMockRow(ctrl)
		mockRow.EXPECT().Scan(gomock.Any()).Return(nil)

		row := PgxRow{Row: mockRow}

		require.NoError(t, row.Scan(new(string)))
	})
}

type fakeRows struct {
	pgx.Rows

	scanErr error
	err     error
}

func (r fakeRows) Scan(dest ...any) error { return r.scanErr }
func (r fakeRows) Err() error             { return r.err }

func TestPgxRows(t *testing.T) {
	t.Run("Scan maps errors", func(t *testing.T) {
		rows := PgxRows{Rows: fakeRows{scanErr: pgx.ErrNoRows}}

		require.ErrorIs(t, rows.Scan(new(string)), core_postgres_pool_errors.ErrNoRows)
	})

	t.Run("Scan passes success through", func(t *testing.T) {
		rows := PgxRows{Rows: fakeRows{}}

		require.NoError(t, rows.Scan(new(string)))
	})

	t.Run("Err maps errors", func(t *testing.T) {
		rows := PgxRows{Rows: fakeRows{err: &pgconn.PgError{Code: "23505"}}}

		require.ErrorIs(t, rows.Err(), core_errors.ErrConflict)
	})

	t.Run("Err returns nil when the underlying rows are fine", func(t *testing.T) {
		rows := PgxRows{Rows: fakeRows{}}

		require.NoError(t, rows.Err())
	})
}

type fakeTx struct {
	pgx.Tx

	commitErr   error
	rollbackErr error
	execErr     error
	queryRows   pgx.Rows
	queryErr    error
	queryRow    pgx.Row

	execTag pgconn.CommandTag
}

func (tx *fakeTx) Commit(ctx context.Context) error   { return tx.commitErr }
func (tx *fakeTx) Rollback(ctx context.Context) error { return tx.rollbackErr }
func (tx *fakeTx) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	return tx.execTag, tx.execErr
}

func (tx *fakeTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return tx.queryRows, tx.queryErr
}

func (tx *fakeTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return tx.queryRow
}

func TestPgxTxExec(t *testing.T) {
	t.Run("commit error is mapped", func(t *testing.T) {
		tx := &PgxTx{Tx: &fakeTx{commitErr: pgx.ErrTxClosed}}
		err := tx.Commit(context.Background())

		require.ErrorIs(t, err, core_postgres_pool_errors.ErrUnknown)
	})

	t.Run("commit passes success through", func(t *testing.T) {
		tx := &PgxTx{Tx: &fakeTx{}}
		require.NoError(t, tx.Commit(context.Background()))
	})
}
