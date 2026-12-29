package routes_postgres_repository

import (
	"context"
	"fmt"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_postgres_pool "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool"
)

const getRoutesQuery = `
SELECT id,
	trip_id,
	trip_version,
	version,
	status,
	created_at,
	updated_at
FROM app.routes
WHERE trip_id=$1
	AND deleted_at IS NULL
ORDER BY id;
`

// GetRoutes loads every active route of tripID with full details, ordered by
// ID. Soft-deleted routes are skipped. It returns a nil slice when the trip
// has no active routes.
func (r *RoutesRepository) GetRoutes(
	ctx context.Context,
	tripID int64,
) ([]*domain.Route, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	routeResponses, err := fetchRoutes(ctx, r.pool, tripID)
	if err != nil {
		return nil, err
	}

	for routeRowsInd := range routeResponses {
		route, err := getRoute(ctx, r.pool, tripID, routeResponses[routeRowsInd].ID)
		if err != nil {
			return nil, err
		}
		routeResponses[routeRowsInd] = route
	}

	return routeResponses, nil
}

// fetchRoutes loads the route headers of tripID. The rows are closed before it
// returns, so the pooled connection is released before the nested route
// details are loaded.
func fetchRoutes(
	ctx context.Context,
	pool core_postgres_pool.Pool,
	tripID int64,
) ([]*domain.Route, error) {
	var routeResponses []*domain.Route

	routeRows, err := pool.Query(
		ctx,
		getRoutesQuery,
		tripID,
	)
	if err != nil {
		return nil, fmt.Errorf("query routes for trip %d: %w", tripID, err)
	}
	defer routeRows.Close()

	for routeRows.Next() {
		var routeResponse domain.Route
		if err := routeRows.Scan(
			&routeResponse.ID,
			&routeResponse.TripID,
			&routeResponse.TripVersion,
			&routeResponse.Version,
			&routeResponse.Status,
			&routeResponse.CreatedAt,
			&routeResponse.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan route: %w", err)
		}
		routeResponses = append(routeResponses, &routeResponse)
	}
	if err := routeRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate route rows: %w", err)
	}

	return routeResponses, nil
}
