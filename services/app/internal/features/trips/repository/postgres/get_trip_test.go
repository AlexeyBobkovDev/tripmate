package trips_postgres_repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	core_postgres_pool_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/errors"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/mocks"
)

func TestTripsRepository_GetTrip_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRow := mocks.NewMockRow(ctrl)
	mockPool := mocks.NewMockPool(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	ownerID := int64(1)
	tripID := int64(1)

	expectedTrip := testTripFixture()
	expectedTrip.ID = tripID
	expectedTrip.OwnerID = ownerID

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getTripQuery, ownerID, tripID).
		Return(mockRow)

	mockRow.EXPECT().
		Scan(anyArgs(tripScanDestinationsAmount)...).
		DoAndReturn(fillTripScan(t, expectedTrip))

	mockMealRows := mocks.NewMockRows(ctrl)
	mockPool.EXPECT().
		Query(gomock.Any(), getTripMealRequirementsQuery, expectedTrip.ID).
		Return(mockMealRows, nil)
	mockMealRows.EXPECT().Next().Return(false).AnyTimes()
	mockMealRows.EXPECT().Err().Return(nil)
	mockMealRows.EXPECT().Close()

	actualTrip, err := tripsRepository.GetTrip(context.Background(), ownerID, tripID)

	require.NoError(t, err)
	require.NotNil(t, actualTrip)
	assert.Equal(t, expectedTrip, *actualTrip)
}

func TestTripsRepository_GetTrip_ScheduleRoundTrip(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRow := mocks.NewMockRow(ctrl)
	mockPool := mocks.NewMockPool(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	expectedTrip := testTripFixture()
	expectedTrip.DailySchedule = domain.DailySchedule{
		StartTime: "06:15",
		EndTime:   "23:40",
	}

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getTripQuery, gomock.Any(), gomock.Any()).
		Return(mockRow)
	mockRow.EXPECT().
		Scan(anyArgs(tripScanDestinationsAmount)...).
		DoAndReturn(fillTripScan(t, expectedTrip))

	mockMealRows := mocks.NewMockRows(ctrl)
	mockPool.EXPECT().
		Query(gomock.Any(), getTripMealRequirementsQuery, gomock.Any()).
		Return(mockMealRows, nil)
	mockMealRows.EXPECT().Next().Return(false).AnyTimes()
	mockMealRows.EXPECT().Err().Return(nil)
	mockMealRows.EXPECT().Close()

	actualTrip, err := tripsRepository.GetTrip(context.Background(), int64(1), int64(1))

	require.NoError(t, err)
	require.NotNil(t, actualTrip)
	assert.Equal(t, expectedTrip.DailySchedule, actualTrip.DailySchedule)
}

// pgx decodes a timestamptz into time.Local, so the location of the scanned
// value depends on the process time zone. The repository must format the same
// instant it stored (the wall clock written by CreateTrip/PatchTrip), not the
// driver's local representation, otherwise the schedule shifts whenever the
// service runs outside UTC.
func TestTripsRepository_GetTrip_ScheduleIsIndependentOfScanLocation(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRow := mocks.NewMockRow(ctrl)
	mockPool := mocks.NewMockPool(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	expectedTrip := testTripFixture()
	expectedTrip.DailySchedule = domain.DailySchedule{
		StartTime: "09:00",
		EndTime:   "18:00",
	}

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getTripQuery, gomock.Any(), gomock.Any()).
		Return(mockRow)

	fillScan := fillTripScan(t, expectedTrip)
	// Non-UTC location, as returned by pgx when time.Local is not UTC.
	scanLocation := time.FixedZone("UTC+3", 3*60*60)
	mockRow.EXPECT().
		Scan(anyArgs(tripScanDestinationsAmount)...).
		DoAndReturn(func(dest ...any) error {
			if err := fillScan(dest...); err != nil {
				return err
			}
			*dest[9].(*time.Time) = dest[9].(*time.Time).In(scanLocation)
			*dest[10].(*time.Time) = dest[10].(*time.Time).In(scanLocation)
			return nil
		})

	mockMealRows := mocks.NewMockRows(ctrl)
	mockPool.EXPECT().
		Query(gomock.Any(), getTripMealRequirementsQuery, gomock.Any()).
		Return(mockMealRows, nil)
	mockMealRows.EXPECT().Next().Return(false).AnyTimes()
	mockMealRows.EXPECT().Err().Return(nil)
	mockMealRows.EXPECT().Close()

	actualTrip, err := tripsRepository.GetTrip(context.Background(), int64(1), int64(1))

	require.NoError(t, err)
	require.NotNil(t, actualTrip)
	assert.Equal(t, expectedTrip.DailySchedule, actualTrip.DailySchedule)
}

func TestTripsRepository_GetTrip_ScanError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRow := mocks.NewMockRow(ctrl)
	mockPool := mocks.NewMockPool(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	scanError := errors.New("query row error")

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getTripQuery, int64(1), int64(1)).
		Return(mockRow)
	mockRow.EXPECT().
		Scan(anyArgs(tripScanDestinationsAmount)...).
		Return(scanError)

	actualTrip, err := tripsRepository.GetTrip(context.Background(), int64(1), int64(1))

	require.ErrorIs(t, err, scanError)
	assert.Nil(t, actualTrip)
}

func TestTripsRepository_GetTrip_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRow := mocks.NewMockRow(ctrl)
	mockPool := mocks.NewMockPool(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getTripQuery, int64(1), int64(1)).
		Return(mockRow)
	mockRow.EXPECT().
		Scan(anyArgs(tripScanDestinationsAmount)...).
		Return(core_postgres_pool_errors.ErrNoRows)

	actualTrip, err := tripsRepository.GetTrip(context.Background(), int64(1), int64(1))

	require.ErrorIs(t, err, core_postgres_pool_errors.ErrNoRows)
	require.ErrorIs(t, err, core_errors.ErrNotFound)
	assert.Nil(t, actualTrip)
}

func TestTripsRepository_GetTrip_NotFoundMappedFromPgx(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRow := mocks.NewMockRow(ctrl)
	mockPool := mocks.NewMockPool(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getTripQuery, int64(1), int64(1)).
		Return(mockRow)
	mockRow.EXPECT().
		Scan(anyArgs(tripScanDestinationsAmount)...).
		Return(errors.Join(pgx.ErrNoRows, core_errors.ErrNotFound))

	actualTrip, err := tripsRepository.GetTrip(context.Background(), int64(1), int64(1))

	require.ErrorIs(t, err, pgx.ErrNoRows)
	require.ErrorIs(t, err, core_errors.ErrNotFound)
	assert.Nil(t, actualTrip)
}

func TestTripsRepository_GetTrip_MealRequirementsQueryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRow := mocks.NewMockRow(ctrl)
	mockPool := mocks.NewMockPool(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getTripQuery, int64(1), int64(1)).
		Return(mockRow)
	mockRow.EXPECT().
		Scan(anyArgs(tripScanDestinationsAmount)...).
		DoAndReturn(fillTripScan(t, testTripFixture()))

	mealRequirementsError := errors.New("meal requirements query error")
	mockPool.
		EXPECT().
		Query(gomock.Any(), getTripMealRequirementsQuery, gomock.Any()).
		Return(nil, mealRequirementsError)

	actualTrip, err := tripsRepository.GetTrip(context.Background(), int64(1), int64(1))

	require.ErrorIs(t, err, mealRequirementsError)
	assert.Nil(t, actualTrip)
}

func TestTripsRepository_GetTrip_MealRequirementsScanError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRow := mocks.NewMockRow(ctrl)
	mockPool := mocks.NewMockPool(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getTripQuery, int64(1), int64(1)).
		Return(mockRow)
	mockRow.EXPECT().
		Scan(anyArgs(tripScanDestinationsAmount)...).
		DoAndReturn(fillTripScan(t, testTripFixture()))

	mockMealRows := mocks.NewMockRows(ctrl)
	mockPool.
		EXPECT().
		Query(gomock.Any(), getTripMealRequirementsQuery, gomock.Any()).
		Return(mockMealRows, nil)
	mockMealRows.EXPECT().Next().Return(true)
	mockMealRows.EXPECT().Scan(anyArgs(6)...).Return(errors.New("meal requirements scan error"))
	mockMealRows.EXPECT().Close()

	actualTrip, err := tripsRepository.GetTrip(context.Background(), int64(1), int64(1))

	require.Error(t, err)
	assert.Nil(t, actualTrip)
}

func TestTripsRepository_GetTrip_MealRequirements_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRow := mocks.NewMockRow(ctrl)
	mockPool := mocks.NewMockPool(ctrl)
	tripsRepository := NewTripsRepository(mockPool)

	expectedTrip := testTripFixture()
	expectedTrip.ID = 1
	expectedTrip.OwnerID = 1

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.
		EXPECT().
		QueryRow(gomock.Any(), getTripQuery, int64(1), int64(1)).
		Return(mockRow)
	mockRow.EXPECT().
		Scan(anyArgs(tripScanDestinationsAmount)...).
		DoAndReturn(fillTripScan(t, expectedTrip))

	mockMealRows := mocks.NewMockRows(ctrl)
	mockPool.
		EXPECT().
		Query(gomock.Any(), getTripMealRequirementsQuery, expectedTrip.ID).
		Return(mockMealRows, nil)
	gomock.InOrder(
		mockMealRows.EXPECT().Next().Return(true),
		mockMealRows.EXPECT().Scan(anyArgs(6)...).DoAndReturn(fillMealRequirementScan(t)),
		mockMealRows.EXPECT().Next().Return(false),
		mockMealRows.EXPECT().Err().Return(nil),
	)
	mockMealRows.EXPECT().Close()

	actualTrip, err := tripsRepository.GetTrip(context.Background(), int64(1), int64(1))

	require.NoError(t, err)
	require.NotNil(t, actualTrip)
	require.Len(t, actualTrip.MealRequirements, 1)
	assert.Equal(t, domain.MealBreakfast, actualTrip.MealRequirements[0].Type)
	assert.Equal(t, 30*time.Minute, actualTrip.MealRequirements[0].Duration)
}
