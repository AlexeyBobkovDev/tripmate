package trips_service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/trips/service/mocks"
)

func TestTripsService_PatchTrip_InvalidIDs(t *testing.T) {
	tests := invalidTripIDCases()

	startDate := time.Now().Add(24 * time.Hour)
	endDate := startDate
	tripPatch := domain.NewTripPatch(
		1,
		1,
		domain.Nullable[string]{Value: nil, Set: false},
		domain.Nullable[string]{Value: nil, Set: false},
		domain.Nullable[domain.Coordinates]{Value: nil, Set: false},
		domain.Nullable[time.Time]{Value: &startDate, Set: true},
		domain.Nullable[time.Time]{Value: &endDate, Set: true},
		domain.Nullable[domain.DailySchedule]{Value: nil, Set: false},
		domain.Nullable[[]domain.MealRequirement]{Value: nil, Set: false},
		domain.Nullable[domain.Money]{Value: nil, Set: false},
		domain.Nullable[[]domain.Interest]{Value: nil, Set: false},
		domain.Nullable[string]{Value: nil, Set: false},
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockRepo := mocks.NewMockTripsRepository(ctrl)
			srv := NewTripsService(mockRepo)

			mockRepo.EXPECT().GetTrip(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
			mockRepo.EXPECT().PatchTrip(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

			res, err := srv.PatchTrip(context.Background(), tt.ownerID, tt.tripID, tripPatch)
			require.ErrorIs(t, err, core_errors.ErrBadRequest)
			assert.Nil(t, res)
		})
	}
}

func TestTripsService_PatchTrip_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockTripsRepository(ctrl)
	srv := NewTripsService(mockRepo)

	startDate := time.Now().Add(24 * time.Hour)
	endDate := startDate

	existingTrip := &domain.Trip{
		ID:               1,
		OwnerID:          1,
		Version:          1,
		Name:             "Old Trip",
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
		CreatedAt: time.Now().Add(-72 * time.Hour),
		UpdatedAt: time.Now().Add(-72 * time.Hour),
	}

	newName := "Updated Trip"
	tripPatch := domain.NewTripPatch(
		1,
		1,
		domain.Nullable[string]{Value: &newName, Set: true},
		domain.Nullable[string]{Value: nil, Set: false},
		domain.Nullable[domain.Coordinates]{Value: nil, Set: false},
		domain.Nullable[time.Time]{Value: nil, Set: false},
		domain.Nullable[time.Time]{Value: nil, Set: false},
		domain.Nullable[domain.DailySchedule]{Value: nil, Set: false},
		domain.Nullable[[]domain.MealRequirement]{Value: nil, Set: false},
		domain.Nullable[domain.Money]{Value: nil, Set: false},
		domain.Nullable[[]domain.Interest]{Value: nil, Set: false},
		domain.Nullable[string]{Value: nil, Set: false},
	)

	patchedTrip := *existingTrip
	patchedTrip.Version = 2
	patchedTrip.Name = newName

	mockRepo.EXPECT().
		GetTrip(context.Background(), int64(1), int64(1)).
		Return(existingTrip, nil)

	mockRepo.EXPECT().
		PatchTrip(context.Background(), int64(1), int64(1), gomock.Any()).
		Return(&patchedTrip, nil)

	res, err := srv.PatchTrip(context.Background(), int64(1), int64(1), tripPatch)
	require.NoError(t, err)
	assert.Equal(t, &patchedTrip, res)
}

func TestTripsService_PatchTrip_GetTripError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockTripsRepository(ctrl)
	srv := NewTripsService(mockRepo)

	getErr := errors.New("not found")
	tripPatch := domain.NewTripPatch(
		1,
		1,
		domain.Nullable[string]{Value: nil, Set: false},
		domain.Nullable[string]{Value: nil, Set: false},
		domain.Nullable[domain.Coordinates]{Value: nil, Set: false},
		domain.Nullable[time.Time]{Value: nil, Set: false},
		domain.Nullable[time.Time]{Value: nil, Set: false},
		domain.Nullable[domain.DailySchedule]{Value: nil, Set: false},
		domain.Nullable[[]domain.MealRequirement]{Value: nil, Set: false},
		domain.Nullable[domain.Money]{Value: nil, Set: false},
		domain.Nullable[[]domain.Interest]{Value: nil, Set: false},
		domain.Nullable[string]{Value: nil, Set: false},
	)

	mockRepo.EXPECT().
		GetTrip(context.Background(), int64(1), int64(1)).
		Return(nil, getErr)

	res, err := srv.PatchTrip(context.Background(), int64(1), int64(1), tripPatch)
	require.ErrorIs(t, err, getErr)
	assert.Nil(t, res)
}

func TestTripsService_PatchTrip_VersionMismatch(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockTripsRepository(ctrl)
	srv := NewTripsService(mockRepo)

	existingTrip := &domain.Trip{
		ID:      1,
		OwnerID: 1,
		Version: 2,
	}

	tripPatch := domain.NewTripPatch(
		1,
		1, // Mismatched version
		domain.Nullable[string]{Value: nil, Set: false},
		domain.Nullable[string]{Value: nil, Set: false},
		domain.Nullable[domain.Coordinates]{Value: nil, Set: false},
		domain.Nullable[time.Time]{Value: nil, Set: false},
		domain.Nullable[time.Time]{Value: nil, Set: false},
		domain.Nullable[domain.DailySchedule]{Value: nil, Set: false},
		domain.Nullable[[]domain.MealRequirement]{Value: nil, Set: false},
		domain.Nullable[domain.Money]{Value: nil, Set: false},
		domain.Nullable[[]domain.Interest]{Value: nil, Set: false},
		domain.Nullable[string]{Value: nil, Set: false},
	)

	mockRepo.EXPECT().
		GetTrip(context.Background(), int64(1), int64(1)).
		Return(existingTrip, nil)

	res, err := srv.PatchTrip(context.Background(), int64(1), int64(1), tripPatch)
	require.ErrorIs(t, err, core_errors.ErrConflict)
	assert.Nil(t, res)
}

func TestTripsService_PatchTrip_ApplyPatchError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockTripsRepository(ctrl)
	srv := NewTripsService(mockRepo)

	existingTrip := &domain.Trip{
		ID:      1,
		OwnerID: 1,
		Version: 1,
	}

	tooLongName := strings.Repeat("a", 200)
	tripPatch := domain.NewTripPatch(
		1,
		1,
		domain.Nullable[string]{Value: &tooLongName, Set: true},
		domain.Nullable[string]{Value: nil, Set: false},
		domain.Nullable[domain.Coordinates]{Value: nil, Set: false},
		domain.Nullable[time.Time]{Value: nil, Set: false},
		domain.Nullable[time.Time]{Value: nil, Set: false},
		domain.Nullable[domain.DailySchedule]{Value: nil, Set: false},
		domain.Nullable[[]domain.MealRequirement]{Value: nil, Set: false},
		domain.Nullable[domain.Money]{Value: nil, Set: false},
		domain.Nullable[[]domain.Interest]{Value: nil, Set: false},
		domain.Nullable[string]{Value: nil, Set: false},
	)

	mockRepo.EXPECT().
		GetTrip(context.Background(), int64(1), int64(1)).
		Return(existingTrip, nil)

	res, err := srv.PatchTrip(context.Background(), int64(1), int64(1), tripPatch)
	require.ErrorIs(t, err, core_errors.ErrBadRequest)
	assert.Nil(t, res)
}

func TestTripsService_PatchTrip_RejectsMultiDayDates(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockTripsRepository(ctrl)
	srv := NewTripsService(mockRepo)

	startDate := time.Now().UTC().AddDate(0, 0, 2).Truncate(24 * time.Hour)
	existingTrip := &domain.Trip{
		ID:               1,
		OwnerID:          1,
		Version:          1,
		Name:             "Single-day trip",
		PlanningArea:     "Moscow",
		StartCoordinates: domain.Coordinates{Latitude: 55.7539, Longitude: 37.6208},
		StartDate:        startDate,
		EndDate:          startDate,
		DailySchedule:    domain.DailySchedule{StartTime: "09:00", EndTime: "18:00"},
		MealRequirements: []domain.MealRequirement{},
		Budget:           domain.Money{AmountMinorUnits: 100000, Currency: "RUB"},
		Interests:        []domain.Interest{domain.InterestHistory},
		TimeZone:         "Europe/Moscow",
		CreatedAt:        startDate.AddDate(0, 0, -2),
		UpdatedAt:        startDate.AddDate(0, 0, -2),
	}

	// Changing only the start date while keeping the original end date turns a
	// one-day trip into a multi-day trip, which the product does not support.
	newStartDate := startDate.AddDate(0, 0, 1)
	tripPatch := domain.NewTripPatch(
		1,
		1,
		domain.Nullable[string]{Value: nil, Set: false},
		domain.Nullable[string]{Value: nil, Set: false},
		domain.Nullable[domain.Coordinates]{Value: nil, Set: false},
		domain.Nullable[time.Time]{Value: &newStartDate, Set: true},
		domain.Nullable[time.Time]{Value: nil, Set: false},
		domain.Nullable[domain.DailySchedule]{Value: nil, Set: false},
		domain.Nullable[[]domain.MealRequirement]{Value: nil, Set: false},
		domain.Nullable[domain.Money]{Value: nil, Set: false},
		domain.Nullable[[]domain.Interest]{Value: nil, Set: false},
		domain.Nullable[string]{Value: nil, Set: false},
	)

	mockRepo.EXPECT().
		GetTrip(context.Background(), int64(1), int64(1)).
		Return(existingTrip, nil)
	mockRepo.EXPECT().
		PatchTrip(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Times(0)

	res, err := srv.PatchTrip(context.Background(), int64(1), int64(1), tripPatch)
	require.ErrorIs(t, err, core_errors.ErrInvalidTripEndDate)
	require.ErrorIs(t, err, core_errors.ErrBadRequest)
	assert.Nil(t, res)
	assert.True(t, existingTrip.StartDate.Equal(startDate), "a rejected patch must not mutate the loaded trip")
	assert.True(t, existingTrip.EndDate.Equal(startDate))
}

func TestTripsService_PatchTrip_PatchRepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockTripsRepository(ctrl)
	srv := NewTripsService(mockRepo)

	startDate := time.Now().Add(24 * time.Hour)
	existingTrip := &domain.Trip{
		ID:               1,
		OwnerID:          1,
		Version:          1,
		Name:             "Old Trip",
		PlanningArea:     "Moscow",
		StartCoordinates: domain.Coordinates{Latitude: 55.7539, Longitude: 37.6208},
		StartDate:        startDate,
		EndDate:          startDate,
		DailySchedule:    domain.DailySchedule{StartTime: "09:00", EndTime: "18:00"},
		MealRequirements: []domain.MealRequirement{},
		Budget:           domain.Money{AmountMinorUnits: 100000, Currency: "RUB"},
		Interests:        []domain.Interest{domain.InterestHistory},
		TimeZone:         "Europe/Moscow",
		CreatedAt:        time.Now().Add(-72 * time.Hour),
		UpdatedAt:        time.Now().Add(-72 * time.Hour),
	}

	newName := "Updated Trip"
	tripPatch := domain.NewTripPatch(
		1,
		1,
		domain.Nullable[string]{Value: &newName, Set: true},
		domain.Nullable[string]{Value: nil, Set: false},
		domain.Nullable[domain.Coordinates]{Value: nil, Set: false},
		domain.Nullable[time.Time]{Value: nil, Set: false},
		domain.Nullable[time.Time]{Value: nil, Set: false},
		domain.Nullable[domain.DailySchedule]{Value: nil, Set: false},
		domain.Nullable[[]domain.MealRequirement]{Value: nil, Set: false},
		domain.Nullable[domain.Money]{Value: nil, Set: false},
		domain.Nullable[[]domain.Interest]{Value: nil, Set: false},
		domain.Nullable[string]{Value: nil, Set: false},
	)

	patchErr := errors.New("patch repository error")

	mockRepo.EXPECT().
		GetTrip(context.Background(), int64(1), int64(1)).
		Return(existingTrip, nil)
	mockRepo.EXPECT().
		PatchTrip(context.Background(), int64(1), int64(1), gomock.Any()).
		Return(nil, patchErr)

	res, err := srv.PatchTrip(context.Background(), int64(1), int64(1), tripPatch)
	require.ErrorIs(t, err, patchErr)
	assert.Nil(t, res)
}

func TestTripsService_PatchTrip_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockRepo := mocks.NewMockTripsRepository(ctrl)
	srv := NewTripsService(mockRepo)

	updatedName := "Updated Trip"
	tripPatch := domain.TripPatch{
		Name: domain.Nullable[string]{Value: &updatedName, Set: true},
	}

	repoError := errors.New("repository error")

	mockRepo.EXPECT().
		GetTrip(context.Background(), int64(1), int64(1)).
		Return(nil, repoError)

	_, err := srv.PatchTrip(context.Background(), int64(1), int64(1), &tripPatch)
	require.ErrorIs(t, err, repoError)
}

func TestTripsService_PatchTrip_TransactionCommitError(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockRepo := mocks.NewMockTripsRepository(ctrl)
	srv := NewTripsService(mockRepo)

	tripPatch := domain.TripPatch{
		Name: domain.Nullable[string]{Value: new("Updated Trip"), Set: true},
	}

	commitError := errors.New("commit error")

	mockRepo.EXPECT().
		GetTrip(context.Background(), int64(1), int64(1)).
		Return(nil, commitError)

	_, err := srv.PatchTrip(context.Background(), int64(1), int64(1), &tripPatch)
	require.ErrorIs(t, err, commitError)
}
