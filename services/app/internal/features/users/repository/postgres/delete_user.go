package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

const deleteUserQuery = `
UPDATE app.users
SET deleted_at = NOW(),
	updated_at = NOW(),
	version = version + 1
WHERE id=$1
	AND deleted_at IS NULL;
`

const deleteTripsQuery = `
UPDATE app.trips
SET deleted_at = NOW(),
	updated_at = NOW(),
	version = version + 1
WHERE owner_id=$1
	AND deleted_at IS NULL;
`

const deleteRoutesQuery = `
UPDATE app.routes
SET deleted_at=NOW(),
	updated_at = NOW(),
	version = version + 1
WHERE trip_id IN (
	SELECT id
	FROM app.trips
	WHERE owner_id=$1
	)
	AND deleted_at IS NULL;
`

// DeleteUser soft-deletes userID, all of the user's active trips, and the
// routes of those trips in one transaction. It returns ErrNotFound when the
// user does not exist. The change is committed only on success.
func (s *UsersRepository) DeleteUser(
	ctx context.Context,
	userID int64,
) (err error) {
	ctx, cancel := context.WithTimeout(ctx, s.pool.OpTimeout())
	defer cancel()

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("create transaction to delete user: %w", err)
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

	cmdTag, err := tx.Exec(ctx, deleteUserQuery, userID)
	if err != nil {
		return fmt.Errorf("update user deleted_at field: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("delete user %d: %w", userID, core_errors.ErrNotFound)
	}

	_, err = tx.Exec(ctx, deleteTripsQuery, userID)
	if err != nil {
		return fmt.Errorf("update trip deleted_at field: %w", err)
	}

	_, err = tx.Exec(ctx, deleteRoutesQuery, userID)
	if err != nil {
		return fmt.Errorf("update route deleted_at field: %w", err)
	}

	return nil
}
