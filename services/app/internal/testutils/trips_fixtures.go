package testutils

import (
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
)

const (
	nineAM      = "09:00"
	rubCurrency = "RUB"
)

// TripTest returns a valid persisted trip fixture.
func TripTest() domain.Trip {
	startDate := time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC)
	endDate := startDate
	now := time.Now()

	return domain.Trip{
		ID:           1,
		OwnerID:      1,
		Version:      1,
		Name:         "Walk around Moscow",
		PlanningArea: "Moscow",
		StartCoordinates: domain.Coordinates{
			Latitude:  55.7539,
			Longitude: 37.6208,
		},
		StartDate: startDate,
		EndDate:   endDate,
		DailySchedule: domain.DailySchedule{
			StartTime: nineAM,
			EndTime:   "18:00",
		},
		MealRequirements: []domain.MealRequirement{
			{
				Type:     domain.MealBreakfast,
				Window:   domain.TimeWindow{Start: "08:00", End: nineAM},
				Duration: time.Hour,
				Budget:   domain.Money{AmountMinorUnits: 50000, Currency: rubCurrency},
			},
		},
		Budget: domain.Money{
			AmountMinorUnits: 1500000,
			Currency:         rubCurrency,
		},
		Interests: []domain.Interest{"history", "nature"},
		TimeZone:  "Europe/Moscow",
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// TripPatchTest returns a patch that changes only the trip name.
func TripPatchTest() domain.TripPatch {
	name := "Updated Trip Name"

	tp := domain.NewTripPatch(
		1,
		1,
		domain.Nullable[string]{Value: &name, Set: true},
		domain.Nullable[string]{Set: false},
		domain.Nullable[domain.Coordinates]{Set: false},
		domain.Nullable[time.Time]{Set: false},
		domain.Nullable[time.Time]{Set: false},
		domain.Nullable[domain.DailySchedule]{Set: false},
		domain.Nullable[[]domain.MealRequirement]{Set: false},
		domain.Nullable[domain.Money]{Set: false},
		domain.Nullable[[]domain.Interest]{Set: false},
		domain.Nullable[string]{Set: false},
	)
	return *tp
}

// TripCreateTest returns a valid creation payload for ownerID with a future
// single-day date range.
func TripCreateTest(ownerID int64, name string) *domain.TripCreate {
	startDate := time.Date(time.Now().Year()+1, time.March, 10, 0, 0, 0, 0, time.UTC)
	endDate := startDate

	trip := domain.NewTripCreate(
		name,
		"Moscow",
		domain.Coordinates{
			Latitude:  55.7539,
			Longitude: 37.6208,
		},
		startDate,
		endDate,
		domain.DailySchedule{
			StartTime: nineAM,
			EndTime:   "18:00",
		},
		[]domain.MealRequirement{
			{
				Type:     domain.MealBreakfast,
				Window:   domain.TimeWindow{Start: "08:00", End: nineAM},
				Duration: time.Hour,
				Budget:   domain.Money{AmountMinorUnits: 50000, Currency: rubCurrency},
			},
		},
		domain.Money{
			AmountMinorUnits: 1500000,
			Currency:         rubCurrency,
		},
		[]domain.Interest{"history", "nature"},
		"Europe/Moscow",
	)
	trip.OwnerID = ownerID

	return trip
}
