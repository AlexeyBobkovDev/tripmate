package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// validTripCreate returns a TripCreate that passes validation. Table cases
// override only the fields they exercise.
func validTripCreate() TripCreate {
	return TripCreate{
		OwnerID:          1,
		Name:             "Test Trip",
		PlanningArea:     "Moscow",
		StartCoordinates: Coordinates{Latitude: 55.7539, Longitude: 37.6208},
		StartDate:        time.Date(2035, time.January, 15, 0, 0, 0, 0, time.UTC),
		EndDate:          time.Date(2035, time.January, 15, 0, 0, 0, 0, time.UTC),
		DailySchedule:    DailySchedule{StartTime: "09:00", EndTime: "18:00"},
		MealRequirements: []MealRequirement{},
		Budget:           Money{AmountMinorUnits: 1500000, Currency: "RUB"},
		Interests:        []Interest{InterestHistory},
		TimeZone:         "Europe/Moscow",
	}
}

func TestTripCreate_Validate(t *testing.T) {
	futureDate := time.Now().Add(24 * time.Hour)
	laterDate := time.Now().Add(48 * time.Hour)

	tests := []struct {
		wantErr error
		mutate  func(*TripCreate)
		name    string
	}{
		{
			name: "valid trip create",
		},
		{
			name: "valid trip create with meal requirement",
			mutate: func(create *TripCreate) {
				create.MealRequirements = []MealRequirement{
					{
						Type:     MealBreakfast,
						Window:   TimeWindow{Start: "09:00", End: "10:00"},
						Duration: time.Hour,
						Budget:   Money{AmountMinorUnits: 1500000, Currency: "RUB"},
					},
				}
			},
		},
		{
			name: "invalid multi-day trip - start before end",
			mutate: func(create *TripCreate) {
				create.StartDate = time.Date(2035, time.January, 15, 0, 0, 0, 0, time.UTC)
				create.EndDate = time.Date(2035, time.January, 16, 0, 0, 0, 0, time.UTC)
			},
			wantErr: core_errors.ErrInvalidTripEndDate,
		},
		{
			name: "invalid multi-day trip - start after end",
			mutate: func(create *TripCreate) {
				create.StartDate = time.Date(2035, time.January, 16, 0, 0, 0, 0, time.UTC)
				create.EndDate = time.Date(2035, time.January, 15, 0, 0, 0, 0, time.UTC)
			},
			wantErr: core_errors.ErrInvalidTripEndDate,
		},
		{
			name: "owner ID is validated by the service layer",
			mutate: func(create *TripCreate) {
				create.OwnerID = -1
			},
		},
		{
			name: "invalid name",
			mutate: func(create *TripCreate) {
				create.Name = ""
			},
			wantErr: core_errors.ErrInvalidTripName,
		},
		{
			name: "invalid planning area",
			mutate: func(create *TripCreate) {
				create.PlanningArea = ""
			},
			wantErr: core_errors.ErrInvalidPlanningArea,
		},
		{
			name: "invalid start coordinates",
			mutate: func(create *TripCreate) {
				create.StartCoordinates = Coordinates{Latitude: 200, Longitude: 200}
			},
			wantErr: core_errors.ErrInvalidLatitude,
		},
		{
			name: "invalid start date",
			mutate: func(create *TripCreate) {
				create.StartDate = time.Time{}
			},
			wantErr: core_errors.ErrInvalidTripStartDate,
		},
		{
			name: "invalid start date - past",
			mutate: func(create *TripCreate) {
				create.StartDate = time.Now().AddDate(-1, 0, 0)
			},
			wantErr: core_errors.ErrInvalidTripStartDate,
		},
		{
			name: "invalid end date",
			mutate: func(create *TripCreate) {
				create.EndDate = time.Time{}
			},
			wantErr: core_errors.ErrInvalidTripEndDate,
		},
		{
			name: "invalid end date - past",
			mutate: func(create *TripCreate) {
				create.EndDate = time.Now().AddDate(-1, 0, 0)
			},
			wantErr: core_errors.ErrInvalidTripEndDate,
		},
		{
			name: "invalid end date - before start",
			mutate: func(create *TripCreate) {
				create.StartDate = laterDate
				create.EndDate = futureDate
			},
			wantErr: core_errors.ErrInvalidTripEndDate,
		},
		{
			name: "valid single-day trip - equal start and end",
			mutate: func(create *TripCreate) {
				create.StartDate = futureDate
				create.EndDate = futureDate
			},
		},
		{
			name: "invalid daily schedule",
			mutate: func(create *TripCreate) {
				create.DailySchedule = DailySchedule{}
			},
			wantErr: core_errors.ErrInvalidLocalTime,
		},
		{
			name: "invalid budget",
			mutate: func(create *TripCreate) {
				create.Budget = Money{AmountMinorUnits: 0, Currency: "RUB"}
			},
			wantErr: core_errors.ErrInvalidBudget,
		},
		{
			name: "invalid interests",
			mutate: func(create *TripCreate) {
				create.Interests = []Interest{"invalid"}
			},
			wantErr: core_errors.ErrUnsupportedInterest,
		},
		{
			name: "invalid time zone",
			mutate: func(create *TripCreate) {
				create.TimeZone = "Invalid/Timezone"
			},
			wantErr: core_errors.ErrUnsupportedTimezone,
		},
		{
			name: "invalid meal requirement",
			mutate: func(create *TripCreate) {
				create.MealRequirements = []MealRequirement{
					{
						Type:     MealBreakfast,
						Window:   TimeWindow{Start: "08:00", End: "09:00"},
						Duration: 0,
						Budget:   Money{AmountMinorUnits: 1000, Currency: "RUB"},
					},
				}
			},
			wantErr: core_errors.ErrInvalidMealTimeDuration,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			create := validTripCreate()
			if tt.mutate != nil {
				tt.mutate(&create)
			}

			err := create.Validate()

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}

			require.NoError(t, err)
		})
	}
}

func TestNewTripCreate(t *testing.T) {
	startDate := time.Now().Add(24 * time.Hour)
	create := NewTripCreate(
		"Test Trip",
		"Moscow",
		Coordinates{Latitude: 55.7539, Longitude: 37.6208},
		startDate,
		startDate,
		DailySchedule{StartTime: "09:00", EndTime: "18:00"},
		[]MealRequirement{},
		Money{AmountMinorUnits: 1500000, Currency: "RUB"},
		[]Interest{InterestHistory},
		"Europe/Moscow",
	)

	// Verify all fields are set
	assert.Equal(t, "Test Trip", create.Name)
	assert.Equal(t, "Moscow", create.PlanningArea)
	assert.Equal(t, Coordinates{Latitude: 55.7539, Longitude: 37.6208}, create.StartCoordinates)
	assert.Equal(t, startDate, create.StartDate)
	assert.Equal(t, startDate, create.EndDate)
	assert.Equal(t, DailySchedule{StartTime: "09:00", EndTime: "18:00"}, create.DailySchedule)
	assert.Equal(t, Money{AmountMinorUnits: 1500000, Currency: "RUB"}, create.Budget)
	assert.Equal(t, []Interest{InterestHistory}, create.Interests)
	assert.Equal(t, "Europe/Moscow", create.TimeZone)

	// Verify validation passes
	require.NoError(t, create.Validate())
}
