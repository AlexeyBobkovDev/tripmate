package trips_postgres_repository

import (
	"fmt"
	"testing"
	"time"

	"go.uber.org/mock/gomock"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

const tripScanDestinationsAmount = 18

// invalidDailyScheduleTimeCases covers daily schedule times rejected before
// any query runs; create and patch validate them the same way.
func invalidDailyScheduleTimeCases() []struct {
	expectedError error
	name          string
	startTime     string
	endTime       string
} {
	return []struct {
		expectedError error
		name          string
		startTime     string
		endTime       string
	}{
		{
			name:          "invalid start time",
			startTime:     "not-a-time",
			endTime:       "18:00",
			expectedError: core_errors.ErrInvalidTripStartTime,
		},
		{
			name:          "invalid end time",
			startTime:     "09:00",
			endTime:       "not-a-time",
			expectedError: core_errors.ErrInvalidTripEndTime,
		},
	}
}

// fillMealRequirementScan returns a gomock DoAndReturn callback that fills the
// 6 columns selected by the meal requirement queries.
func fillMealRequirementScan(t *testing.T) func(dest ...any) error {
	t.Helper()

	mealStartTime, err := time.Parse("15:04", "08:00")
	if err != nil {
		t.Fatalf("parse meal start time: %v", err)
	}
	mealEndTime, err := time.Parse("15:04", "09:00")
	if err != nil {
		t.Fatalf("parse meal end time: %v", err)
	}

	return func(dest ...any) error {
		*dest[0].(*domain.MealType) = domain.MealBreakfast
		*dest[1].(*time.Time) = mealStartTime
		*dest[2].(*time.Time) = mealEndTime
		*dest[3].(*int) = 30
		*dest[4].(*int64) = int64(1000)
		*dest[5].(*string) = "RUB"

		return nil
	}
}

// anyArgs returns `amount` gomock.Any() matchers. It is needed for variadic
// methods such as Rows.Scan, where gomock matches each variadic element.
func anyArgs(amount int) []any {
	matchers := make([]any, amount)
	for index := range matchers {
		matchers[index] = gomock.Any()
	}

	return matchers
}

// testTripFixture builds a fully populated domain.Trip without meal
// requirements. Meal requirements are loaded by dedicated queries, so they are
// not part of the trip row scan.
func testTripFixture() domain.Trip {
	startDate := time.Date(2035, time.March, 10, 0, 0, 0, 0, time.UTC)
	createdAt := time.Date(2026, time.September, 9, 17, 0, 45, 0, time.UTC)
	updatedAt := time.Date(2026, time.September, 9, 17, 10, 45, 0, time.UTC)

	return domain.Trip{
		ID:               1,
		OwnerID:          1,
		Version:          1,
		Name:             "Trip to Moscow",
		PlanningArea:     "Moscow",
		StartCoordinates: domain.Coordinates{Latitude: 55.7539, Longitude: 37.6208},
		StartDate:        startDate,
		EndDate:          startDate,
		DailySchedule: domain.DailySchedule{
			StartTime: "09:00",
			EndTime:   "18:00",
		},
		Budget:    domain.Money{AmountMinorUnits: 100000, Currency: "RUB"},
		Interests: []domain.Interest{"history"},
		TimeZone:  "Europe/Moscow",
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}

func testTripCreateFixture(ownerID int64) *domain.TripCreate {
	startDate := time.Date(2035, time.March, 10, 0, 0, 0, 0, time.UTC)

	return &domain.TripCreate{
		OwnerID:          ownerID,
		Name:             "Trip to Moscow",
		PlanningArea:     "Moscow",
		StartCoordinates: domain.Coordinates{Latitude: 55.7539, Longitude: 37.6208},
		StartDate:        startDate,
		EndDate:          startDate,
		DailySchedule: domain.DailySchedule{
			StartTime: "09:00",
			EndTime:   "18:00",
		},
		Budget:    domain.Money{AmountMinorUnits: 100000, Currency: "RUB"},
		Interests: []domain.Interest{"history"},
		TimeZone:  "Europe/Moscow",
	}
}

// fillTripScan returns a gomock DoAndReturn callback that fills the 18 columns
// selected by the trip queries.
func fillTripScan(t *testing.T, trip domain.Trip) func(dest ...any) error {
	t.Helper()

	startTime, err := time.Parse("15:04", string(trip.DailySchedule.StartTime))
	if err != nil {
		t.Fatalf("parse fixture start time: %v", err)
	}
	endTime, err := time.Parse("15:04", string(trip.DailySchedule.EndTime))
	if err != nil {
		t.Fatalf("parse fixture end time: %v", err)
	}

	return func(dest ...any) error {
		if len(dest) != tripScanDestinationsAmount {
			return fmt.Errorf(
				"expected %d scan destinations, got %d",
				tripScanDestinationsAmount,
				len(dest),
			)
		}

		*dest[0].(*int64) = trip.ID
		*dest[1].(*int64) = trip.OwnerID
		*dest[2].(*int64) = trip.Version
		*dest[3].(*string) = trip.Name
		*dest[4].(*string) = trip.PlanningArea
		*dest[5].(*float64) = trip.StartCoordinates.Latitude
		*dest[6].(*float64) = trip.StartCoordinates.Longitude
		*dest[7].(*time.Time) = trip.StartDate
		*dest[8].(*time.Time) = trip.EndDate
		*dest[9].(*time.Time) = startTime
		*dest[10].(*time.Time) = endTime
		*dest[11].(*int64) = trip.Budget.AmountMinorUnits
		*dest[12].(*string) = trip.Budget.Currency
		*dest[13].(*[]domain.Interest) = trip.Interests
		*dest[14].(*string) = trip.TimeZone
		*dest[15].(*time.Time) = trip.CreatedAt
		*dest[16].(*time.Time) = trip.UpdatedAt
		*dest[17].(**time.Time) = trip.DeletedAt

		return nil
	}
}
