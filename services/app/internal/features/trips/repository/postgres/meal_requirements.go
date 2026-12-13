package trips_postgres_repository

import (
	"context"
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	core_postgres_pool "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool"
)

// insertMealRequirements inserts each meal requirement through tx using query
// and returns them as stored, with durations converted from minutes. It returns
// ErrInvalidTripStartTime or ErrInvalidTripEndTime for unparsable windows.
func insertMealRequirements(
	ctx context.Context,
	tx core_postgres_pool.Tx,
	tripID int64,
	mealRequirements []domain.MealRequirement,
	query string,
) ([]domain.MealRequirement, error) {
	inserted := make([]domain.MealRequirement, 0, len(mealRequirements))

	for _, mealRequirement := range mealRequirements {
		var (
			scannedMealRequirement           domain.MealRequirement
			scannedStartTime, scannedEndTime time.Time
		)

		mealStartTime, err := time.Parse("15:04", string(mealRequirement.Window.Start))
		if err != nil {
			return nil, core_errors.ErrInvalidTripStartTime
		}
		mealEndTime, err := time.Parse("15:04", string(mealRequirement.Window.End))
		if err != nil {
			return nil, core_errors.ErrInvalidTripEndTime
		}

		var duration int
		err = tx.QueryRow(
			ctx,
			query,
			tripID,
			mealRequirement.Type,
			mealStartTime,
			mealEndTime,
			mealRequirement.Duration.Minutes(),
			mealRequirement.Budget.AmountMinorUnits,
			mealRequirement.Budget.Currency,
		).Scan(
			&scannedMealRequirement.Type,
			&scannedStartTime,
			&scannedEndTime,
			&duration,
			&scannedMealRequirement.Budget.AmountMinorUnits,
			&scannedMealRequirement.Budget.Currency,
		)
		if err != nil {
			return nil, err
		}

		scannedMealRequirement.Window = domain.TimeWindow{
			Start: domain.LocalTime(scannedStartTime.UTC().Format("15:04")),
			End:   domain.LocalTime(scannedEndTime.UTC().Format("15:04")),
		}
		scannedMealRequirement.Duration = time.Duration(duration) * time.Minute

		inserted = append(inserted, scannedMealRequirement)
	}

	return inserted, nil
}
