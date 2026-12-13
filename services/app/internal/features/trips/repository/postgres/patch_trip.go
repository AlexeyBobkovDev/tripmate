package trips_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	core_postgres_pool_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/errors"
)

const patchTripQuery = `
UPDATE app.trips
SET
	version=version+1,
    name=$4,
    planning_area=$5,
    location_latitude=$6,
    location_longitude=$7,
    start_date=$8,
    end_date=$9,
    start_time=$10,
    end_time=$11,
    amount_minor_units=$12,
    currency=$13,
    interests=$14,
    time_zone=$15,
	updated_at=NOW()
WHERE owner_id=$1 AND id=$2 AND version=$3 AND deleted_at IS NULL
RETURNING
	id,
	owner_id,
	version,
	name,
	planning_area,
	location_latitude,
	location_longitude,
	start_date,
	end_date,
	start_time,
	end_time,
	amount_minor_units,
	currency,
	interests,
	time_zone,
	created_at,
	updated_at,
	deleted_at;
`

const tripExistsQuery = `
SELECT EXISTS(
	SELECT 1
	FROM app.trips
	WHERE owner_id=$1 AND id=$2 AND deleted_at IS NULL
);
`

const deleteTripMealRequirementsQuery = `
DELETE FROM app.meal_requirements
WHERE trip_id=$1;
`

const insertTripMealRequirementsQuery = `
INSERT INTO app.meal_requirements(
	trip_id,
	meal_type,
	start_time,
	end_time,
	visit_duration_minutes,
	amount_minor_units,
	currency
)
VALUES($1, $2, $3, $4, $5, $6, $7)
RETURNING meal_type,
	start_time,
	end_time,
	visit_duration_minutes,
	amount_minor_units,
	currency;
`

// PatchTrip updates tripID of ownerID to the state in trip and replaces its
// meal requirements in one transaction. It returns ErrNotFound when the trip is
// missing and ErrConflict when its version no longer matches. The change is
// committed only on success.
func (r *TripsRepository) PatchTrip(
	ctx context.Context,
	ownerID int64,
	tripID int64,
	trip *domain.Trip,
) (patchedTrip *domain.Trip, err error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin patch trip transaction: %w", err)
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
				err = errors.Join(err, rollbackErr)
			}
			return
		}
		err = tx.Commit(ctx)
		if err != nil {
			patchedTrip = nil
		}
	}()

	var tripResponse domain.Trip
	startTime, err := time.Parse("15:04", string(trip.DailySchedule.StartTime))
	if err != nil {
		return nil, core_errors.ErrInvalidTripStartTime
	}
	endTime, err := time.Parse("15:04", string(trip.DailySchedule.EndTime))
	if err != nil {
		return nil, core_errors.ErrInvalidTripEndTime
	}

	var scannedStartTime, scannedEndTime time.Time

	err = tx.QueryRow(
		ctx,
		patchTripQuery,
		ownerID,
		tripID,
		trip.Version,
		trip.Name,
		trip.PlanningArea,
		trip.StartCoordinates.Latitude,
		trip.StartCoordinates.Longitude,
		trip.StartDate,
		trip.EndDate,
		startTime,
		endTime,
		trip.Budget.AmountMinorUnits,
		trip.Budget.Currency,
		trip.Interests,
		trip.TimeZone,
	).Scan(
		&tripResponse.ID,
		&tripResponse.OwnerID,
		&tripResponse.Version,
		&tripResponse.Name,
		&tripResponse.PlanningArea,
		&tripResponse.StartCoordinates.Latitude,
		&tripResponse.StartCoordinates.Longitude,
		&tripResponse.StartDate,
		&tripResponse.EndDate,
		&scannedStartTime,
		&scannedEndTime,
		&tripResponse.Budget.AmountMinorUnits,
		&tripResponse.Budget.Currency,
		&tripResponse.Interests,
		&tripResponse.TimeZone,
		&tripResponse.CreatedAt,
		&tripResponse.UpdatedAt,
		&tripResponse.DeletedAt,
	)
	if err != nil {
		if !errors.Is(err, core_postgres_pool_errors.ErrNoRows) {
			return nil, fmt.Errorf("update trip: %w", err)
		}

		var exists bool

		checkErr := r.pool.QueryRow(ctx, tripExistsQuery, ownerID, tripID).Scan(&exists)
		if checkErr != nil {
			return nil, fmt.Errorf(
				"check trip %d after patch matched no rows: %w",
				tripID,
				checkErr,
			)
		}
		if !exists {
			return nil, fmt.Errorf(
				"patch trip %d: %w",
				tripID,
				core_errors.ErrNotFound,
			)
		}

		return nil, fmt.Errorf(
			"patch trip %d: version conflict: %w",
			tripID,
			errors.Join(err, core_errors.ErrConflict),
		)
	}

	tripResponse.DailySchedule = domain.DailySchedule{
		StartTime: domain.LocalTime(startTime.UTC().Format("15:04")),
		EndTime:   domain.LocalTime(endTime.UTC().Format("15:04")),
	}

	// Delete all existing meal requirements for the trip
	_, err = tx.Exec(ctx, deleteTripMealRequirementsQuery, tripResponse.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to delete trip meal requirements: %w", err)
	}

	// Insert new meal requirements
	insertedMealRequirements, err := insertMealRequirements(
		ctx,
		tx,
		tripResponse.ID,
		trip.MealRequirements,
		insertTripMealRequirementsQuery,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to patch trip's meal requirement: %w", err)
	}
	tripResponse.MealRequirements = append(tripResponse.MealRequirements, insertedMealRequirements...)

	return &tripResponse, nil
}
