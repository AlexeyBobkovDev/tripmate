package trips_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	core_postgres_pool "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool"
	core_postgres_pool_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/errors"
)

const getTripsQuery = `
SELECT id
FROM app.trips
WHERE owner_id=$1
	AND deleted_at IS NULL;
`

// GetTrips loads every active trip of ownerID with full details. It returns an
// empty, non-nil slice when there are none.
func (r *TripsRepository) GetTrips(
	ctx context.Context,
	ownerID int64,
) (*[]domain.Trip, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tripsIDs, err := fetchTripIDs(ctx, r.pool, ownerID)
	if err != nil {
		return nil, err
	}

	trips := make([]domain.Trip, len(tripsIDs))
	for tripInd, tripID := range tripsIDs {
		tripResponse, err := getTrip(ctx, r.pool, ownerID, tripID)
		if err != nil {
			return nil, err
		}

		trips[tripInd] = *tripResponse
	}
	return &trips, nil
}

// fetchTripIDs loads the IDs of the active trips of ownerID. The rows are
// closed before it returns, so the pooled connection is released before the
// nested trip details are loaded.
func fetchTripIDs(
	ctx context.Context,
	pool core_postgres_pool.Pool,
	ownerID int64,
) ([]int64, error) {
	tripRows, err := pool.Query(
		ctx,
		getTripsQuery,
		ownerID,
	)
	if err != nil {
		if errors.Is(err, core_postgres_pool_errors.ErrNoRows) {
			return nil, fmt.Errorf(
				"get trips for owner %d: %w",
				ownerID,
				core_errors.NewError(
					errors.Join(err, core_errors.ErrNotFound),
					core_errors.CategoryNotFound,
				),
			)
		}
		return nil, fmt.Errorf("query trips for owner %d: %w", ownerID, err)
	}
	defer tripRows.Close()

	var tripsIDs []int64
	for tripRows.Next() {
		var tripID int64
		if err := tripRows.Scan(&tripID); err != nil {
			return nil, fmt.Errorf("scan trips ids: %w", err)
		}
		tripsIDs = append(tripsIDs, tripID)
	}
	if err := tripRows.Err(); err != nil {
		return nil, fmt.Errorf("failed to scan trip ids: %w", err)
	}

	return tripsIDs, nil
}
