package routes_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

const deleteRouteQuery = `
UPDATE app.routes
SET deleted_at=NOW(),
	updated_at = NOW(),
	version = version + 1
WHERE trip_id=$1
	AND id=$2
	AND deleted_at IS NULL;
`

// DeleteRoute soft-deletes route routeID of tripID. Its days, stops, and legs
// stay stored but are no longer reachable through route reads. It returns
// ErrNotFound when no such active route exists. The deletion is committed only
// on success.
func (r *RoutesRepository) DeleteRoute(
	ctx context.Context,
	tripID int64,
	routeID int64,
) (err error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("create transaction: %w", err)
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
				err = errors.Join(err, rollbackErr)
			}
			return
		}
		err = tx.Commit(ctx)
	}()

	cmdTag, err := tx.Exec(
		ctx,
		deleteRouteQuery,
		tripID,
		routeID,
	)
	if err != nil {
		return fmt.Errorf("update route deleted_at field: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("the route %d does not exist: %w", routeID, core_errors.ErrNotFound)
	}
	return nil
}
