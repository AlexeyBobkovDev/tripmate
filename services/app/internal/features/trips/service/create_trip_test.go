package trips_service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/trips/service/mocks"
)

func TestTripsService_CreateTrip_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTripsRepository := mocks.NewMockTripsRepository(ctrl)
	tripsService := NewTripsService(mockTripsRepository)

	startDate := time.Now().Add(24 * time.Hour)
	endDate := startDate

	tripCreate := domain.TripCreate{
		OwnerID:          1,
		Name:             "Trip to Moscow",
		PlanningArea:     "Moscow",
		StartCoordinates: domain.Coordinates{Latitude: 55.7539, Longitude: 37.6208},
		StartDate:        startDate,
		EndDate:          endDate,
		DailySchedule:    domain.DailySchedule{StartTime: "09:00", EndTime: "18:00"},
		MealRequirements: []domain.MealRequirement{
			{
				Type:     domain.MealBreakfast,
				Window:   domain.TimeWindow{Start: "08:00", End: "09:00"},
				Duration: time.Hour,
				Budget:   domain.Money{AmountMinorUnits: 50000, Currency: "RUB"},
			},
		},
		Budget:    domain.Money{AmountMinorUnits: 100000, Currency: "RUB"},
		Interests: []domain.Interest{"history"},
		TimeZone:  "Europe/Moscow",
	}

	expectedTrip := &domain.Trip{
		ID:               1,
		OwnerID:          tripCreate.OwnerID,
		Version:          1,
		Name:             tripCreate.Name,
		PlanningArea:     tripCreate.PlanningArea,
		StartCoordinates: tripCreate.StartCoordinates,
		StartDate:        tripCreate.StartDate,
		EndDate:          tripCreate.EndDate,
		DailySchedule:    tripCreate.DailySchedule,
		MealRequirements: tripCreate.MealRequirements,
		Budget:           tripCreate.Budget,
		Interests:        tripCreate.Interests,
		TimeZone:         tripCreate.TimeZone,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
		DeletedAt:        nil,
	}

	mockTripsRepository.
		EXPECT().
		CreateTrip(context.Background(), tripCreate.OwnerID, &tripCreate).
		Return(expectedTrip, nil)

	returnedTrip, err := tripsService.CreateTrip(context.Background(), tripCreate.OwnerID, &tripCreate)
	require.NoError(t, err)
	assert.Equal(t, expectedTrip, returnedTrip)
}

func TestTripsService_CreateTrip_ValidationError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTripsRepository := mocks.NewMockTripsRepository(ctrl)
	tripsService := NewTripsService(mockTripsRepository)

	tests := []struct {
		name    string
		trip    domain.TripCreate
		ownerID int64
	}{
		{
			name:    "invalid owner ID",
			ownerID: 0,
			trip: domain.TripCreate{
				OwnerID: 0,
			},
		},
		{
			name:    "empty name",
			ownerID: 1,
			trip: domain.TripCreate{
				OwnerID: 1,
				Name:    "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockTripsRepository.EXPECT().CreateTrip(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

			returnedTrip, err := tripsService.CreateTrip(context.Background(), tt.ownerID, &tt.trip)
			require.Nil(t, returnedTrip)
			require.Error(t, err)
		})
	}
}

func TestTripsService_CreateTrip_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTripsRepository := mocks.NewMockTripsRepository(ctrl)
	tripsService := NewTripsService(mockTripsRepository)

	startDate := time.Now().Add(24 * time.Hour)
	endDate := startDate

	tripCreate := domain.TripCreate{
		OwnerID:          1,
		Name:             "Trip to Moscow",
		PlanningArea:     "Moscow",
		StartCoordinates: domain.Coordinates{Latitude: 55.7539, Longitude: 37.6208},
		StartDate:        startDate,
		EndDate:          endDate,
		DailySchedule:    domain.DailySchedule{StartTime: "09:00", EndTime: "18:00"},
		MealRequirements: []domain.MealRequirement{
			{
				Type:     domain.MealBreakfast,
				Window:   domain.TimeWindow{Start: "08:00", End: "09:00"},
				Duration: time.Hour,
				Budget:   domain.Money{AmountMinorUnits: 50000, Currency: "RUB"},
			},
		},
		Budget:    domain.Money{AmountMinorUnits: 100000, Currency: "RUB"},
		Interests: []domain.Interest{"history"},
		TimeZone:  "Europe/Moscow",
	}

	repoError := fmt.Errorf("database error")

	mockTripsRepository.
		EXPECT().
		CreateTrip(context.Background(), tripCreate.OwnerID, &tripCreate).
		Return(nil, repoError)

	returnedTrip, err := tripsService.CreateTrip(context.Background(), tripCreate.OwnerID, &tripCreate)
	require.Nil(t, returnedTrip)
	require.ErrorIs(t, err, repoError)
}
