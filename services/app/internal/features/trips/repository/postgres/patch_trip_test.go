package trips_postgres_repository

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	domain "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	core_postgres_pool_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/errors"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/mocks"
)

func TestTripsRepository_PatchTrip_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	ownerID := int64(1)
	tripID := int64(1)
	tripPatch := testTripFixture()
	tripPatch.ID = tripID
	tripPatch.OwnerID = ownerID
	tripPatch.Version = 2
	tripPatch.Name = "Updated trip"

	expectedTrip := tripPatch
	expectedTrip.Version = 3
	expectedTrip.DailySchedule = tripPatch.DailySchedule

	// Expect transaction creation
	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)

	// Expect query on transaction
	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			patchTripQuery,
			ownerID,
			tripID,
			tripPatch.Version,
			tripPatch.Name,
			tripPatch.PlanningArea,
			tripPatch.StartCoordinates.Latitude,
			tripPatch.StartCoordinates.Longitude,
			tripPatch.StartDate,
			tripPatch.EndDate,
			gomock.Any(), // startTime (will be parsed)
			gomock.Any(), // endTime (will be parsed)
			tripPatch.Budget.AmountMinorUnits,
			tripPatch.Budget.Currency,
			tripPatch.Interests,
			tripPatch.TimeZone,
		).
		Return(mockRow)

	// Expect scan
	mockRow.EXPECT().
		Scan(anyArgs(tripScanDestinationsAmount)...).
		DoAndReturn(fillTripScan(t, expectedTrip))

	// Expect deletion of existing meal requirements
	mockTx.EXPECT().Exec(gomock.Any(), deleteTripMealRequirementsQuery, tripID).Return(pgconn.CommandTag{}, nil)

	// Expect insertion of new meal requirements (if any)
	if len(tripPatch.MealRequirements) > 0 {
		mockTx.EXPECT().
			QueryRow(
				gomock.Any(),
				insertTripMealRequirementsQuery,
				gomock.Any(),
				gomock.Any(),
				gomock.Any(),
				gomock.Any(),
				gomock.Any(),
				gomock.Any(),
				gomock.Any(),
			).
			Return(mockRow)
	}

	// Expect transaction commit (success case)
	mockTx.EXPECT().Commit(gomock.Any()).Return(nil)
	// In the production code, there's a defer that calls Rollback,
	// but it's a no-op if Commit succeeds
	mockTx.EXPECT().Rollback(gomock.Any()).Return(nil).AnyTimes()

	actualTrip, err := tripsRepository.PatchTrip(
		context.Background(),
		ownerID,
		tripID,
		&tripPatch,
	)

	require.NoError(t, err)
	require.NotNil(t, actualTrip)
	assert.Equal(t, expectedTrip, *actualTrip)
}

// A failed commit must not be reported as success: the caller would treat an
// uncommitted patch as persisted.
func TestTripsRepository_PatchTrip_CommitErrorIsReturned(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	ownerID := int64(1)
	tripID := int64(1)
	tripPatch := testTripFixture()
	tripPatch.ID = tripID
	tripPatch.OwnerID = ownerID
	tripPatch.Version = 2

	expectedTrip := tripPatch
	expectedTrip.Version = 3
	commitErr := errors.New("commit failed")

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)
	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			patchTripQuery,
			ownerID,
			tripID,
			tripPatch.Version,
			tripPatch.Name,
			tripPatch.PlanningArea,
			tripPatch.StartCoordinates.Latitude,
			tripPatch.StartCoordinates.Longitude,
			tripPatch.StartDate,
			tripPatch.EndDate,
			gomock.Any(),
			gomock.Any(),
			tripPatch.Budget.AmountMinorUnits,
			tripPatch.Budget.Currency,
			tripPatch.Interests,
			tripPatch.TimeZone,
		).
		Return(mockRow)
	mockRow.EXPECT().
		Scan(anyArgs(tripScanDestinationsAmount)...).
		DoAndReturn(fillTripScan(t, expectedTrip))
	mockTx.EXPECT().Exec(gomock.Any(), deleteTripMealRequirementsQuery, tripID).Return(pgconn.CommandTag{}, nil)
	mockTx.EXPECT().Commit(gomock.Any()).Return(commitErr)
	mockTx.EXPECT().Rollback(gomock.Any()).Return(nil).AnyTimes()

	actualTrip, err := tripsRepository.PatchTrip(context.Background(), ownerID, tripID, &tripPatch)

	require.ErrorIs(t, err, commitErr)
	assert.Nil(t, actualTrip)
}

func TestTripsRepository_PatchTrip_ScanError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	tripPatch := testTripFixture()
	updateError := errors.New("update error")

	// Expect transaction creation
	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)

	// Expect query on transaction
	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			patchTripQuery,
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).
		Return(mockRow)
	mockRow.EXPECT().
		Scan(anyArgs(tripScanDestinationsAmount)...).
		Return(updateError)

	// Expect transaction rollback (error case)
	mockTx.EXPECT().Rollback(gomock.Any()).Return(nil).AnyTimes()

	actualTrip, err := tripsRepository.PatchTrip(
		context.Background(),
		int64(1),
		int64(1),
		&tripPatch,
	)

	require.ErrorIs(t, err, updateError)
	assert.Nil(t, actualTrip)
}

func TestTripsRepository_PatchTrip_VersionConflict(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	mockExistsRow := mocks.NewMockRow(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	tripPatch := testTripFixture()

	// Expect transaction creation
	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)

	// Expect query on transaction - returns no rows
	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			patchTripQuery,
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).
		Return(mockRow)
	mockRow.EXPECT().
		Scan(anyArgs(tripScanDestinationsAmount)...).
		Return(core_postgres_pool_errors.ErrNoRows)

	// Expect query on pool (not transaction) for exists check
	mockPool.EXPECT().
		QueryRow(gomock.Any(), tripExistsQuery, int64(1), int64(1)).
		Return(mockExistsRow)
	mockExistsRow.EXPECT().
		Scan(gomock.Any()).
		DoAndReturn(func(dest ...any) error {
			*dest[0].(*bool) = true
			return nil
		})

	// Expect transaction rollback (error case)
	mockTx.EXPECT().Rollback(gomock.Any()).Return(nil).AnyTimes()

	actualTrip, err := tripsRepository.PatchTrip(
		context.Background(),
		int64(1),
		int64(1),
		&tripPatch,
	)

	require.ErrorIs(t, err, core_errors.ErrConflict)
	require.ErrorIs(t, err, core_postgres_pool_errors.ErrNoRows)
	assert.Nil(t, actualTrip)
}

func TestTripsRepository_PatchTrip_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	mockExistsRow := mocks.NewMockRow(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	tripPatch := testTripFixture()

	// Expect transaction creation
	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)

	// Expect query on transaction - returns no rows
	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			patchTripQuery,
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).
		Return(mockRow)
	mockRow.EXPECT().
		Scan(anyArgs(tripScanDestinationsAmount)...).
		Return(core_postgres_pool_errors.ErrNoRows)

	// Expect query on pool (not transaction) for exists check
	mockPool.EXPECT().
		QueryRow(gomock.Any(), tripExistsQuery, int64(1), int64(1)).
		Return(mockExistsRow)
	mockExistsRow.EXPECT().
		Scan(gomock.Any()).
		DoAndReturn(func(dest ...any) error {
			*dest[0].(*bool) = false
			return nil
		})

	// Expect transaction rollback (error case)
	mockTx.EXPECT().Rollback(gomock.Any()).Return(nil).AnyTimes()

	actualTrip, err := tripsRepository.PatchTrip(
		context.Background(),
		int64(1),
		int64(1),
		&tripPatch,
	)

	require.ErrorIs(t, err, core_errors.ErrNotFound)
	assert.Nil(t, actualTrip)
}

func TestTripsRepository_PatchTrip_ExistsCheckError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	mockExistsRow := mocks.NewMockRow(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	tripPatch := testTripFixture()
	existsCheckError := errors.New("exists check error")

	// Expect transaction creation
	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)

	// Expect query on transaction - returns no rows
	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			patchTripQuery,
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).
		Return(mockRow)
	mockRow.EXPECT().
		Scan(anyArgs(tripScanDestinationsAmount)...).
		Return(core_postgres_pool_errors.ErrNoRows)

	// Expect query on pool (not transaction) for exists check
	mockPool.EXPECT().
		QueryRow(gomock.Any(), tripExistsQuery, int64(1), int64(1)).
		Return(mockExistsRow)
	mockExistsRow.EXPECT().
		Scan(gomock.Any()).
		Return(existsCheckError)

	// Expect transaction rollback (error case)
	mockTx.EXPECT().Rollback(gomock.Any()).Return(nil).AnyTimes()

	actualTrip, err := tripsRepository.PatchTrip(
		context.Background(),
		int64(1),
		int64(1),
		&tripPatch,
	)

	require.ErrorIs(t, err, existsCheckError)
	assert.Nil(t, actualTrip)
}

func TestTripsRepository_PatchTrip_BeginError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	tripPatch := testTripFixture()

	beginError := errors.New("begin error")

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, beginError)

	actualTrip, err := tripsRepository.PatchTrip(context.Background(), int64(1), int64(1), &tripPatch)

	require.ErrorIs(t, err, beginError)
	assert.Nil(t, actualTrip)
}

func TestTripsRepository_PatchTrip_InvalidDailyScheduleTime(t *testing.T) {
	tests := invalidDailyScheduleTimeCases()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockPool := mocks.NewMockPool(ctrl)
			mockTx := mocks.NewMockTx(ctrl)
			tripsRepository := NewTripsRepository(mockPool)
			mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
			mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)
			mockTx.EXPECT().Rollback(gomock.Any()).Return(nil).AnyTimes()
			tripPatch := testTripFixture()
			tripPatch.DailySchedule = domain.DailySchedule{
				StartTime: domain.LocalTime(tt.startTime),
				EndTime:   domain.LocalTime(tt.endTime),
			}

			actualTrip, err := tripsRepository.PatchTrip(context.Background(), int64(1), int64(1), &tripPatch)

			require.ErrorIs(t, err, tt.expectedError)
			assert.Nil(t, actualTrip)
		})
	}
}

func TestTripsRepository_PatchTrip_RollbackErrorIsJoined(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	rollbackError := errors.New("rollback error")
	tripPatch := testTripFixture()
	tripPatch.DailySchedule = domain.DailySchedule{
		StartTime: domain.LocalTime("not-a-time"),
		EndTime:   domain.LocalTime("18:00"),
	}

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)
	mockTx.EXPECT().Rollback(gomock.Any()).Return(rollbackError)

	actualTrip, err := tripsRepository.PatchTrip(context.Background(), int64(1), int64(1), &tripPatch)

	require.ErrorIs(t, err, core_errors.ErrInvalidTripStartTime)
	require.ErrorIs(t, err, rollbackError)
	assert.Nil(t, actualTrip)
}

func TestTripsRepository_PatchTrip_MealRequirementsDeleteError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockCommandTag := mocks.NewMockCommandTag(ctrl)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	tripPatch := testTripFixture()
	tripPatch.ID = 1
	tripPatch.OwnerID = 1
	tripPatch.Version = 2

	deleteError := errors.New("delete meal requirements error")

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			patchTripQuery,
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).
		Return(mockRow)
	mockRow.EXPECT().Scan(anyArgs(tripScanDestinationsAmount)...).DoAndReturn(fillTripScan(t, tripPatch))

	mockTx.EXPECT().
		Exec(gomock.Any(), deleteTripMealRequirementsQuery, gomock.Any()).
		Return(mockCommandTag, deleteError)
	mockTx.EXPECT().Rollback(gomock.Any()).Return(nil).AnyTimes()

	actualTrip, err := tripsRepository.PatchTrip(context.Background(), int64(1), int64(1), &tripPatch)

	require.ErrorIs(t, err, deleteError)
	assert.Nil(t, actualTrip)
}

func TestTripsRepository_PatchTrip_MealRequirements_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockCommandTag := mocks.NewMockCommandTag(ctrl)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	mockMealRow := mocks.NewMockRow(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	tripPatch := testTripFixture()
	tripPatch.ID = 1
	tripPatch.OwnerID = 1
	tripPatch.Version = 2
	tripPatch.MealRequirements = []domain.MealRequirement{
		{
			Type:     domain.MealBreakfast,
			Window:   domain.TimeWindow{Start: domain.LocalTime("08:00"), End: domain.LocalTime("09:00")},
			Duration: 30 * time.Minute,
			Budget:   domain.Money{AmountMinorUnits: 1000, Currency: "RUB"},
		},
	}

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			patchTripQuery,
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).
		Return(mockRow)
	mockRow.EXPECT().Scan(anyArgs(tripScanDestinationsAmount)...).DoAndReturn(fillTripScan(t, tripPatch))

	mockTx.EXPECT().
		Exec(gomock.Any(), deleteTripMealRequirementsQuery, gomock.Any()).
		Return(mockCommandTag, nil)
	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			insertTripMealRequirementsQuery,
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).
		Return(mockMealRow)
	mockMealRow.EXPECT().Scan(anyArgs(6)...).DoAndReturn(fillMealRequirementScan(t))
	mockTx.EXPECT().Commit(gomock.Any()).Return(nil)
	mockTx.EXPECT().Rollback(gomock.Any()).Return(nil).AnyTimes()

	actualTrip, err := tripsRepository.PatchTrip(context.Background(), int64(1), int64(1), &tripPatch)

	require.NoError(t, err)
	require.NotNil(t, actualTrip)
	require.Len(t, actualTrip.MealRequirements, 1)
	assert.Equal(t, domain.MealBreakfast, actualTrip.MealRequirements[0].Type)
	assert.Equal(t, 30*time.Minute, actualTrip.MealRequirements[0].Duration)
}

func TestTripsRepository_PatchTrip_MealRequirementInsertError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockCommandTag := mocks.NewMockCommandTag(ctrl)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	mockMealRow := mocks.NewMockRow(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	tripPatch := testTripFixture()
	tripPatch.ID = 1
	tripPatch.OwnerID = 1
	tripPatch.Version = 2
	tripPatch.MealRequirements = []domain.MealRequirement{
		{
			Type:     domain.MealBreakfast,
			Window:   domain.TimeWindow{Start: domain.LocalTime("08:00"), End: domain.LocalTime("09:00")},
			Duration: 30 * time.Minute,
			Budget:   domain.Money{AmountMinorUnits: 1000, Currency: "RUB"},
		},
	}
	insertError := errors.New("meal insert error")

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			patchTripQuery,
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).
		Return(mockRow)
	mockRow.EXPECT().Scan(anyArgs(tripScanDestinationsAmount)...).DoAndReturn(fillTripScan(t, tripPatch))

	mockTx.EXPECT().
		Exec(gomock.Any(), deleteTripMealRequirementsQuery, gomock.Any()).
		Return(mockCommandTag, nil)
	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			insertTripMealRequirementsQuery,
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
			gomock.Any(),
		).
		Return(mockMealRow)
	mockMealRow.EXPECT().Scan(anyArgs(6)...).Return(insertError)
	mockTx.EXPECT().Rollback(gomock.Any()).Return(nil).AnyTimes()

	actualTrip, err := tripsRepository.PatchTrip(context.Background(), int64(1), int64(1), &tripPatch)

	require.ErrorIs(t, err, insertError)
	assert.Nil(t, actualTrip)
}

func TestTripsRepository_PatchTrip_MealRequirementInvalidStartTime(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockCommandTag := mocks.NewMockCommandTag(ctrl)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	tripsRepository := NewTripsRepository(mockPool)
	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)
	mockTx.EXPECT().Rollback(gomock.Any()).Return(nil).AnyTimes()

	tripPatch := testTripFixture()
	tripPatch.MealRequirements = []domain.MealRequirement{
		{
			Type:     domain.MealBreakfast,
			Window:   domain.TimeWindow{Start: domain.LocalTime("not-a-time"), End: domain.LocalTime("09:00")},
			Duration: 30 * time.Minute,
			Budget:   domain.Money{AmountMinorUnits: 1000, Currency: "RUB"},
		},
	}

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			patchTripQuery,
			int64(1),
			int64(1),
			tripPatch.Version,
			tripPatch.Name,
			tripPatch.PlanningArea,
			tripPatch.StartCoordinates.Latitude,
			tripPatch.StartCoordinates.Longitude,
			tripPatch.StartDate,
			tripPatch.EndDate,
			gomock.Any(),
			gomock.Any(),
			tripPatch.Budget.AmountMinorUnits,
			tripPatch.Budget.Currency,
			tripPatch.Interests,
			tripPatch.TimeZone,
		).
		Return(mockRow)
	mockRow.EXPECT().Scan(anyArgs(tripScanDestinationsAmount)...).DoAndReturn(fillTripScan(t, tripPatch))
	mockTx.EXPECT().Exec(gomock.Any(), deleteTripMealRequirementsQuery, gomock.Any()).Return(mockCommandTag, nil)

	actualTrip, err := tripsRepository.PatchTrip(context.Background(), int64(1), int64(1), &tripPatch)

	require.ErrorIs(t, err, core_errors.ErrInvalidTripStartTime)
	assert.Nil(t, actualTrip)
}

func TestTripsRepository_PatchTrip_MealRequirementInvalidEndTime(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockCommandTag := mocks.NewMockCommandTag(ctrl)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	tripsRepository := NewTripsRepository(mockPool)
	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)
	mockTx.EXPECT().Rollback(gomock.Any()).Return(nil).AnyTimes()

	tripPatch := testTripFixture()
	tripPatch.MealRequirements = []domain.MealRequirement{
		{
			Type:     domain.MealBreakfast,
			Window:   domain.TimeWindow{Start: domain.LocalTime("08:00"), End: domain.LocalTime("not-a-time")},
			Duration: 30 * time.Minute,
			Budget:   domain.Money{AmountMinorUnits: 1000, Currency: "RUB"},
		},
	}

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			patchTripQuery,
			int64(1),
			int64(1),
			tripPatch.Version,
			tripPatch.Name,
			tripPatch.PlanningArea,
			tripPatch.StartCoordinates.Latitude,
			tripPatch.StartCoordinates.Longitude,
			tripPatch.StartDate,
			tripPatch.EndDate,
			gomock.Any(),
			gomock.Any(),
			tripPatch.Budget.AmountMinorUnits,
			tripPatch.Budget.Currency,
			tripPatch.Interests,
			tripPatch.TimeZone,
		).
		Return(mockRow)
	mockRow.EXPECT().Scan(anyArgs(tripScanDestinationsAmount)...).DoAndReturn(fillTripScan(t, tripPatch))
	mockTx.EXPECT().Exec(gomock.Any(), deleteTripMealRequirementsQuery, gomock.Any()).Return(mockCommandTag, nil)

	actualTrip, err := tripsRepository.PatchTrip(context.Background(), int64(1), int64(1), &tripPatch)

	require.ErrorIs(t, err, core_errors.ErrInvalidTripEndTime)
	assert.Nil(t, actualTrip)
}

// A successful patch must refresh app.trips.updated_at, otherwise clients keep
// seeing the creation timestamp after a modification (soft deletes already set
// it explicitly).
func TestTripsRepository_PatchTripQuery_BumpsUpdatedAt(t *testing.T) {
	setClause, _, found := strings.Cut(patchTripQuery, "WHERE")
	require.True(t, found)

	require.Contains(t, strings.ToUpper(setClause), "UPDATED_AT")
}
