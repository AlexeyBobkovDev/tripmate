package trips_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

const createTripQuery = `
INSERT INTO app.trips (
    owner_id,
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
    time_zone
)
VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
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

const createTripMealRequirementsQuery = `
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

// CreateTrip inserts trip for ownerID with its meal requirements in one
// transaction and returns the stored trip. Unparsable schedule times return
// ErrInvalidTripStartTime or ErrInvalidTripEndTime. The transaction is committed
// on success and rolled back on error; ctx is bounded by the pool's operation
// timeout.
func (r *TripsRepository) CreateTrip(
	ctx context.Context,
	ownerID int64,
	trip *domain.TripCreate,
) (createdTrip *domain.Trip, err error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin create trip transaction: %w", err)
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
			createdTrip = nil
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
		createTripQuery,
		ownerID,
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
		return nil, fmt.Errorf("create trip: %w", err)
	}
	tripResponse.DailySchedule = domain.DailySchedule{
		StartTime: domain.LocalTime(scannedStartTime.UTC().Format("15:04")),
		EndTime:   domain.LocalTime(scannedEndTime.UTC().Format("15:04")),
	}

	insertedMealRequirements, err := insertMealRequirements(
		ctx,
		tx,
		tripResponse.ID,
		trip.MealRequirements,
		createTripMealRequirementsQuery,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create trip meal requirements: %w", err)
	}
	tripResponse.MealRequirements = append(tripResponse.MealRequirements, insertedMealRequirements...)
	return &tripResponse, nil
}
