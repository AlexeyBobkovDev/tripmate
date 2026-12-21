package places_postgres_repository

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// stubDB fails when the repository unexpectedly touches the database.
type stubDB struct {
	calls int
}

func (s *stubDB) Begin(context.Context) (pgx.Tx, error) {
	s.calls++
	return nil, assert.AnError
}

func (s *stubDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	s.calls++
	return nil, assert.AnError
}

func (s *stubDB) QueryRow(context.Context, string, ...any) pgx.Row {
	s.calls++
	return nil
}

func (s *stubDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	s.calls++
	return pgconn.CommandTag{}, assert.AnError
}

func TestRepository_DeactivateMissing_EmptySeenDoesNothing(t *testing.T) {
	t.Parallel()

	pool := &stubDB{}
	repository := New(pool)

	deactivated, err := repository.DeactivateMissing(context.Background(), 1, "osm", nil)

	require.NoError(t, err)
	assert.Zero(t, deactivated)
	assert.Zero(t, pool.calls, "an empty upstream list must never deactivate places")
}

// blockingDB answers every call only when the context ends, like a hung query.
type blockingDB struct{}

func (b *blockingDB) Begin(ctx context.Context) (pgx.Tx, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func (b *blockingDB) Query(ctx context.Context, _ string, _ ...any) (pgx.Rows, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func (b *blockingDB) QueryRow(ctx context.Context, _ string, _ ...any) pgx.Row {
	return blockingRow{ctx: ctx}
}

func (b *blockingDB) Exec(ctx context.Context, _ string, _ ...any) (pgconn.CommandTag, error) {
	<-ctx.Done()
	return pgconn.CommandTag{}, ctx.Err()
}

// blockingRow waits for the context before reporting its error.
type blockingRow struct {
	ctx context.Context
}

func (r blockingRow) Scan(_ ...any) error {
	<-r.ctx.Done()
	return r.ctx.Err()
}

func TestRepository_OpTimeoutBoundsAQuery(t *testing.T) {
	t.Parallel()

	repository := New(&blockingDB{})
	repository.OpTimeout = 10 * time.Millisecond

	_, err := repository.CityID(context.Background(), "Nizhny Novgorod")

	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestRepository_OpTimeoutBoundsATransaction(t *testing.T) {
	t.Parallel()

	repository := New(&blockingDB{})
	repository.OpTimeout = 10 * time.Millisecond

	err := repository.InsertPlace(context.Background(), 1, domain.PlaceSource{}, domain.Place{})

	require.ErrorIs(t, err, context.DeadlineExceeded)
}
