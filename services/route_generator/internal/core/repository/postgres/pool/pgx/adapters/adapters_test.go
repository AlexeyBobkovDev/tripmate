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

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
	core_postgres_pool_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/repository/postgres/pool/errors"
	pool_mocks "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/repository/postgres/pool/mocks"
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
		{name: "no rows", err: pgx.ErrNoRows, contains: []error{core_postgres_pool_errors.ErrNoRows}},
		{name: "wrapped no rows", err: fmt.Errorf("scan: %w", pgx.ErrNoRows), contains: []error{core_postgres_pool_errors.ErrNoRows}},
		{name: "unique violation becomes conflict", err: uniqueViolation, contains: []error{core_errors.ErrConflict}},
		{name: "foreign key violation", err: foreignKeyViolation, contains: []error{core_postgres_pool_errors.ErrViolatedForeignKey}},
		{name: "unknown pg error code", err: checkViolation, contains: []error{core_postgres_pool_errors.ErrUnknown}},
		{name: "plain error", err: errors.New("connection reset"), contains: []error{core_postgres_pool_errors.ErrUnknown}},
		{name: "wrapped pg error", err: fmt.Errorf("exec: %w", uniqueViolation), contains: []error{core_errors.ErrConflict}},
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

func TestPgxRowScan(t *testing.T) {
	t.Run("maps no rows", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		mockRow := pool_mocks.NewMockRow(ctrl)
		mockRow.EXPECT().Scan(gomock.Any()).Return(pgx.ErrNoRows)

		row := PgxRow{Row: mockRow}
		require.ErrorIs(t, row.Scan(new(string)), core_postgres_pool_errors.ErrNoRows)
	})

	t.Run("maps unique violation to conflict", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		mockRow := pool_mocks.NewMockRow(ctrl)
		mockRow.EXPECT().Scan(gomock.Any()).Return(&pgconn.PgError{Code: "23505"})

		row := PgxRow{Row: mockRow}
		require.ErrorIs(t, row.Scan(new(string)), core_errors.ErrConflict)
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

	scanErr     error
	err         error
	nextResults []bool
	nextCalls   int
	closed      bool
	commandTag  pgconn.CommandTag
}

func (r *fakeRows) Scan(dest ...any) error { return r.scanErr }
func (r *fakeRows) Err() error             { return r.err }
func (r *fakeRows) Next() bool {
	if r.nextCalls >= len(r.nextResults) {
		return false
	}
	result := r.nextResults[r.nextCalls]
	r.nextCalls++
	return result
}
func (r *fakeRows) Close()                        { r.closed = true }
func (r *fakeRows) CommandTag() pgconn.CommandTag { return r.commandTag }

func TestPgxRows(t *testing.T) {
	t.Run("Scan maps errors", func(t *testing.T) {
		rows := PgxRows{Rows: &fakeRows{scanErr: pgx.ErrNoRows}}
		require.ErrorIs(t, rows.Scan(new(string)), core_postgres_pool_errors.ErrNoRows)
	})

	t.Run("Scan passes success through", func(t *testing.T) {
		rows := PgxRows{Rows: &fakeRows{}}
		require.NoError(t, rows.Scan(new(string)))
	})

	t.Run("Err maps errors", func(t *testing.T) {
		rows := PgxRows{Rows: &fakeRows{err: &pgconn.PgError{Code: "23505"}}}
		require.ErrorIs(t, rows.Err(), core_errors.ErrConflict)
	})

	t.Run("Err returns nil when the underlying rows are fine", func(t *testing.T) {
		rows := PgxRows{Rows: &fakeRows{}}
		require.NoError(t, rows.Err())
	})

	t.Run("Next delegates", func(t *testing.T) {
		underlying := &fakeRows{nextResults: []bool{true, false}}
		rows := PgxRows{Rows: underlying}

		require.True(t, rows.Next())
		require.False(t, rows.Next())
		require.False(t, rows.Next())
	})

	t.Run("Close delegates", func(t *testing.T) {
		underlying := &fakeRows{}
		rows := PgxRows{Rows: underlying}

		rows.Close()

		require.True(t, underlying.closed)
	})

	t.Run("CommandTag wraps the tag", func(t *testing.T) {
		tag := pgconn.NewCommandTag("INSERT 0 1")
		rows := PgxRows{Rows: &fakeRows{commandTag: tag}}

		converted := rows.CommandTag()

		require.Equal(t, int64(1), converted.RowsAffected())
	})
}

type fakeTx struct {
	pgx.Tx

	commitErr   error
	rollbackErr error
	execTag     pgconn.CommandTag
	execErr     error
	queryRows   pgx.Rows
	queryErr    error
	queryRow    pgx.Row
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

func TestPgxTx(t *testing.T) {
	t.Run("Commit maps errors", func(t *testing.T) {
		tx := &PgxTx{Tx: &fakeTx{commitErr: pgx.ErrTxClosed}}
		require.ErrorIs(t, tx.Commit(context.Background()), core_postgres_pool_errors.ErrUnknown)
	})

	t.Run("Commit passes success through", func(t *testing.T) {
		tx := &PgxTx{Tx: &fakeTx{}}
		require.NoError(t, tx.Commit(context.Background()))
	})

	t.Run("Rollback maps errors", func(t *testing.T) {
		tx := &PgxTx{Tx: &fakeTx{rollbackErr: pgx.ErrTxClosed}}
		require.ErrorIs(t, tx.Rollback(context.Background()), core_postgres_pool_errors.ErrUnknown)
	})

	t.Run("Rollback passes success through", func(t *testing.T) {
		tx := &PgxTx{Tx: &fakeTx{}}
		require.NoError(t, tx.Rollback(context.Background()))
	})

	t.Run("Exec maps errors", func(t *testing.T) {
		tx := &PgxTx{Tx: &fakeTx{execErr: pgx.ErrNoRows}}
		tag, err := tx.Exec(context.Background(), "SQL")
		require.ErrorIs(t, err, core_postgres_pool_errors.ErrNoRows)
		require.Nil(t, tag)
	})

	t.Run("Exec wraps the command tag", func(t *testing.T) {
		tx := &PgxTx{Tx: &fakeTx{execTag: pgconn.NewCommandTag("DELETE 3")}}

		tag, err := tx.Exec(context.Background(), "SQL")

		require.NoError(t, err)
		require.NotNil(t, tag)
		require.Equal(t, int64(3), tag.RowsAffected())
	})

	t.Run("Query maps errors", func(t *testing.T) {
		tx := &PgxTx{Tx: &fakeTx{queryErr: pgx.ErrNoRows}}
		rows, err := tx.Query(context.Background(), "SQL")
		require.ErrorIs(t, err, core_postgres_pool_errors.ErrNoRows)
		require.Nil(t, rows)
	})

	t.Run("Query wraps rows", func(t *testing.T) {
		underlying := &fakeRows{}
		tx := &PgxTx{Tx: &fakeTx{queryRows: underlying}}

		rows, err := tx.Query(context.Background(), "SQL")

		require.NoError(t, err)
		require.NotNil(t, rows)
		rows.Close()
		require.True(t, underlying.closed)
	})

	t.Run("QueryRow wraps the row", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		mockRow := pool_mocks.NewMockRow(ctrl)
		mockRow.EXPECT().Scan(gomock.Any()).Return(pgx.ErrNoRows)

		tx := &PgxTx{Tx: &fakeTx{queryRow: mockRow}}

		row := tx.QueryRow(context.Background(), "SQL")

		require.ErrorIs(t, row.Scan(), core_postgres_pool_errors.ErrNoRows)
	})
}
