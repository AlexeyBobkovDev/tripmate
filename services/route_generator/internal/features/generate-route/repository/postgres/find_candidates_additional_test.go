package generate_route_postgres_repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
	core_postgres_pool "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/repository/postgres/pool"
	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/repository/postgres/pool/mocks"
	generate_route_service "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/service"
)

func destinations(n int) []any {
	args := make([]any, n)
	for i := range args {
		args[i] = gomock.Any()
	}
	return args
}

func expectRows(rows *mocks.MockRows, scanArgs int, apply func(...any) error) {
	rows.EXPECT().Next().Return(true)
	rows.EXPECT().Scan(destinations(scanArgs)...).DoAndReturn(apply)
	rows.EXPECT().Next().Return(false)
	rows.EXPECT().Err().Return(nil)
	rows.EXPECT().Close()
}

// expectOperationTimeout lets FindCandidates derive its bounded database
// context from the pool's configured operation timeout; it must be consulted
// exactly once per operation.
func expectOperationTimeout(mockPool *mocks.MockPool) {
	mockPool.EXPECT().OpTimeout().Return(time.Minute)
}

func TestFindCandidates_SuccessWithWorkingHours(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	expectOperationTimeout(mockPool)
	mockPlaceRows := mocks.NewMockRows(ctrl)
	mockScheduleRows := mocks.NewMockRows(ctrl)
	mockExceptionRows := mocks.NewMockRows(ctrl)
	repository := NewGenerateRouteRepository(mockPool)

	criteria := generate_route_service.FindCandidatesCriteria{
		CityName:  "Nizhny Novgorod",
		Interests: []domain.Interest{domain.InterestHistory},
		Date:      time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC),
	}
	websiteURL := "https://example.com"
	phone := "+7-900-000-00-00"

	mockPool.EXPECT().
		Query(gomock.Any(), queryGetPlaces, criteria.CityName, criteria.Interests).
		Return(mockPlaceRows, nil)
	expectRows(mockPlaceRows, 15, func(args ...any) error {
		*args[0].(*int64) = 7
		*args[1].(*string) = "Nizhny Novgorod"
		*args[2].(*string) = "Kremlin"
		*args[3].(*string) = "Old fortress"
		*args[4].(*domain.PlaceType) = domain.PlaceType(domain.PlaceTypeExterior)
		*args[5].(*[]domain.Category) = []domain.Category{domain.CategoryHistorical}
		*args[6].(*[]domain.Interest) = []domain.Interest{domain.InterestHistory}
		*args[7].(*float64) = 44.0020
		*args[8].(*float64) = 56.3287
		*args[9].(*string) = "Kremlin st."
		*args[10].(**string) = &websiteURL
		*args[11].(**string) = &phone
		*args[12].(*int) = 90
		*args[13].(*string) = "active"
		*args[14].(*domain.OpeningHoursStatus) = domain.OpeningHoursStatusKnown
		return nil
	})

	mockPool.EXPECT().
		Query(gomock.Any(), queryGetOpeningHours, int64(7)).
		Return(mockScheduleRows, nil)
	expectRows(mockScheduleRows, 4, func(args ...any) error {
		*args[0].(*int) = 5
		*args[1].(**int) = new(4*1440 + 9)
		*args[2].(**int) = new(4*1440 + 18)
		*args[3].(*bool) = false
		return nil
	})

	mockPool.EXPECT().
		Query(gomock.Any(), queryGetOpeningHoursExceptions, int64(7), criteria.Date).
		Return(mockExceptionRows, nil)
	expectRows(mockExceptionRows, 4, func(args ...any) error {
		*args[0].(*time.Time) = criteria.Date
		*args[1].(**int) = new(12)
		*args[2].(**int) = new(16)
		*args[3].(*bool) = false
		return nil
	})

	places, err := repository.FindCandidates(context.Background(), criteria)

	require.NoError(t, err)
	require.Len(t, places, 1)
	place := places[0]
	assert.Equal(t, int64(7), place.ID)
	assert.Equal(t, "Nizhny Novgorod", place.CityName)
	assert.Equal(t, "Kremlin", place.Name)
	assert.Equal(t, "Old fortress", place.Description)
	assert.Equal(t, domain.PlaceType(domain.PlaceTypeExterior), place.PlaceType)
	assert.Equal(t, []domain.Category{domain.CategoryHistorical}, place.Categories)
	assert.Equal(t, []domain.Interest{domain.InterestHistory}, place.Interests)
	assert.InDelta(t, 44.0020, place.Longitude, 1e-6)
	assert.InDelta(t, 56.3287, place.Latitude, 1e-6)
	assert.Equal(t, "Kremlin st.", place.Address)
	require.NotNil(t, place.WebsiteURL)
	assert.Equal(t, websiteURL, *place.WebsiteURL)
	require.NotNil(t, place.Phone)
	assert.Equal(t, phone, *place.Phone)
	assert.Equal(t, 90, place.VisitDurationMinutes)
	assert.Equal(t, "active", place.Status)
	assert.Equal(t, domain.OpeningHoursStatusKnown, place.OpeningHoursStatus)
	require.Len(t, place.Schedule, 1)
	assert.Equal(t, 5, place.Schedule[0].WeekDayNumber)
	require.NotNil(t, place.Schedule[0].OpensAt)
	assert.Equal(t, 9, *place.Schedule[0].OpensAt)
	require.Len(t, place.Exceptions, 1)
	assert.True(t, place.Exceptions[0].ExceptionDate.Equal(criteria.Date))
}

func TestFindCandidates_NoPlaces(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	expectOperationTimeout(mockPool)
	mockPlaceRows := mocks.NewMockRows(ctrl)
	repository := NewGenerateRouteRepository(mockPool)

	mockPool.EXPECT().
		Query(gomock.Any(), queryGetPlaces, gomock.Any(), gomock.Any()).
		Return(mockPlaceRows, nil)
	mockPlaceRows.EXPECT().Next().Return(false)
	mockPlaceRows.EXPECT().Err().Return(nil)
	mockPlaceRows.EXPECT().Close()

	places, err := repository.FindCandidates(context.Background(), generate_route_service.FindCandidatesCriteria{})

	require.NoError(t, err)
	assert.Empty(t, places)
}

func TestFindCandidates_PlacesQueryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	expectOperationTimeout(mockPool)
	repository := NewGenerateRouteRepository(mockPool)
	queryErr := errors.New("query failed")

	mockPool.EXPECT().
		Query(gomock.Any(), queryGetPlaces, gomock.Any(), gomock.Any()).
		Return(nil, queryErr)

	places, err := repository.FindCandidates(context.Background(), generate_route_service.FindCandidatesCriteria{})

	require.ErrorIs(t, err, queryErr)
	require.ErrorContains(t, err, "query candidate places")
	assert.Nil(t, places)
}

func TestFindCandidates_PlacesScanError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	expectOperationTimeout(mockPool)
	mockPlaceRows := mocks.NewMockRows(ctrl)
	repository := NewGenerateRouteRepository(mockPool)
	scanErr := errors.New("scan failed")

	mockPool.EXPECT().
		Query(gomock.Any(), queryGetPlaces, gomock.Any(), gomock.Any()).
		Return(mockPlaceRows, nil)
	mockPlaceRows.EXPECT().Next().Return(true)
	mockPlaceRows.EXPECT().Scan(destinations(15)...).Return(scanErr)
	mockPlaceRows.EXPECT().Close()

	places, err := repository.FindCandidates(context.Background(), generate_route_service.FindCandidatesCriteria{})

	require.ErrorIs(t, err, scanErr)
	require.ErrorContains(t, err, "scan candidate place")
	assert.Nil(t, places)
}

func TestFindCandidates_PlacesRowsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	expectOperationTimeout(mockPool)
	mockPlaceRows := mocks.NewMockRows(ctrl)
	repository := NewGenerateRouteRepository(mockPool)
	rowsErr := errors.New("rows failed")

	mockPool.EXPECT().
		Query(gomock.Any(), queryGetPlaces, gomock.Any(), gomock.Any()).
		Return(mockPlaceRows, nil)
	mockPlaceRows.EXPECT().Next().Return(false)
	mockPlaceRows.EXPECT().Err().Return(rowsErr)
	mockPlaceRows.EXPECT().Close()

	places, err := repository.FindCandidates(context.Background(), generate_route_service.FindCandidatesCriteria{})

	require.ErrorIs(t, err, rowsErr)
	require.ErrorContains(t, err, "iterate candidate places")
	assert.Nil(t, places)
}

func TestFindCandidates_PlacesRowsErrNoRowsIsIgnored(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	expectOperationTimeout(mockPool)
	mockPlaceRows := mocks.NewMockRows(ctrl)
	repository := NewGenerateRouteRepository(mockPool)

	mockPool.EXPECT().
		Query(gomock.Any(), queryGetPlaces, gomock.Any(), gomock.Any()).
		Return(mockPlaceRows, nil)
	mockPlaceRows.EXPECT().Next().Return(false)
	mockPlaceRows.EXPECT().Err().Return(pgx.ErrNoRows)
	mockPlaceRows.EXPECT().Close()

	places, err := repository.FindCandidates(context.Background(), generate_route_service.FindCandidatesCriteria{})

	require.NoError(t, err)
	assert.Empty(t, places)
}

// OPTIMEOUT is a required setting and the pool exposes it so that database
// operations can be bounded. FindCandidates must derive its query context
// from it, otherwise a stalled query keeps the RPC alive until the client
// gives up.
func TestFindCandidates_BoundsTheQueryByTheOperationTimeout(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	expectOperationTimeout(mockPool)
	repository := NewGenerateRouteRepository(mockPool)

	mockPool.EXPECT().
		Query(gomock.Any(), queryGetPlaces, gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ string, _ ...any) (core_postgres_pool.Rows, error) {
			_, hasDeadline := ctx.Deadline()
			require.True(t, hasDeadline, "the database query must be bounded by the configured OPTIMEOUT")
			return nil, errors.New("stop after the deadline check")
		})

	_, _ = repository.FindCandidates(
		context.Background(),
		generate_route_service.FindCandidatesCriteria{},
	)
}

// route_generator.place_opening_hours stores minutes since the start of the
// week: the migration constrains opens_at to
// [(day_of_week-1)*1440, day_of_week*1440). domain.WorkingHours pairs each
// interval with a concrete Date, the exception intervals are stored
// day-relative (0..1439), and the contract of organizeWorkingHours assumes
// minutes from midnight of that Date. FindCandidates therefore has to
// normalize the recurring schedule; otherwise Wednesday 09:00 reaches the
// organizer as 3420 ("57:00") while an exception on the same day stays 540.
func TestFindCandidates_OpeningHoursAreRelativeToTheirDay(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	expectOperationTimeout(mockPool)
	mockPlaceRows := mocks.NewMockRows(ctrl)
	mockScheduleRows := mocks.NewMockRows(ctrl)
	mockExceptionRows := mocks.NewMockRows(ctrl)
	repository := NewGenerateRouteRepository(mockPool)

	criteria := generate_route_service.FindCandidatesCriteria{
		CityName:  "Nizhny Novgorod",
		Interests: []domain.Interest{domain.InterestHistory},
		Date:      time.Date(2030, time.May, 8, 9, 0, 0, 0, time.UTC), // Wednesday
	}

	mockPool.EXPECT().
		Query(gomock.Any(), queryGetPlaces, criteria.CityName, criteria.Interests).
		Return(mockPlaceRows, nil)
	expectRows(mockPlaceRows, 15, func(args ...any) error {
		*args[0].(*int64) = 7
		*args[13].(*string) = "active"
		*args[14].(*domain.OpeningHoursStatus) = domain.OpeningHoursStatusKnown
		return nil
	})

	// Wednesday (day_of_week = 3) 09:00-18:00 as stored by the database.
	mockPool.EXPECT().
		Query(gomock.Any(), queryGetOpeningHours, int64(7)).
		Return(mockScheduleRows, nil)
	expectRows(mockScheduleRows, 4, func(args ...any) error {
		*args[0].(*int) = 3
		*args[1].(**int) = new(2*1440 + 9*60)
		*args[2].(**int) = new(2*1440 + 18*60)
		*args[3].(*bool) = false
		return nil
	})

	mockPool.EXPECT().
		Query(gomock.Any(), queryGetOpeningHoursExceptions, int64(7), criteria.Date).
		Return(mockExceptionRows, nil)
	expectRows(mockExceptionRows, 4, func(args ...any) error {
		*args[0].(*time.Time) = criteria.Date
		return nil
	})

	places, err := repository.FindCandidates(context.Background(), criteria)

	require.NoError(t, err)
	require.Len(t, places, 1)
	require.Len(t, places[0].Schedule, 1)
	require.NotNil(t, places[0].Schedule[0].OpensAt)
	require.NotNil(t, places[0].Schedule[0].ClosesAt)
	assert.Equal(t, 9*60, *places[0].Schedule[0].OpensAt, "opening time must be minutes from midnight of the working-hours date")
	assert.Equal(t, 18*60, *places[0].Schedule[0].ClosesAt, "closing time must be minutes from midnight of the working-hours date")
}

// placeRowExpectation prepares a single place so that the opening-hours
// queries are reached.
func placeRowExpectation(t *testing.T, mockPool *mocks.MockPool) {
	t.Helper()

	ctrl := gomock.NewController(t)
	mockPlaceRows := mocks.NewMockRows(ctrl)
	mockPool.EXPECT().
		Query(gomock.Any(), queryGetPlaces, gomock.Any(), gomock.Any()).
		Return(mockPlaceRows, nil)
	expectRows(mockPlaceRows, 15, func(args ...any) error {
		*args[0].(*int64) = 1
		*args[4].(*domain.PlaceType) = domain.PlaceType(domain.PlaceTypeExterior)
		*args[5].(*[]domain.Category) = []domain.Category{}
		*args[6].(*[]domain.Interest) = []domain.Interest{}
		*args[13].(*string) = "active"
		*args[14].(*domain.OpeningHoursStatus) = domain.OpeningHoursStatusKnown
		return nil
	})
}

func TestFindCandidates_OpeningHoursQueryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	expectOperationTimeout(mockPool)
	repository := NewGenerateRouteRepository(mockPool)
	queryErr := errors.New("opening hours query failed")

	placeRowExpectation(t, mockPool)
	mockPool.EXPECT().
		Query(gomock.Any(), queryGetOpeningHours, int64(1)).
		Return(nil, queryErr)

	places, err := repository.FindCandidates(context.Background(), generate_route_service.FindCandidatesCriteria{})

	require.ErrorIs(t, err, queryErr)
	require.ErrorContains(t, err, "get opening hours for place")
	assert.Nil(t, places)
}

func TestFindCandidates_OpeningHoursScanError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	expectOperationTimeout(mockPool)
	mockScheduleRows := mocks.NewMockRows(ctrl)
	repository := NewGenerateRouteRepository(mockPool)
	scanErr := errors.New("opening hours scan failed")

	placeRowExpectation(t, mockPool)
	mockPool.EXPECT().
		Query(gomock.Any(), queryGetOpeningHours, int64(1)).
		Return(mockScheduleRows, nil)
	mockScheduleRows.EXPECT().Next().Return(true)
	mockScheduleRows.EXPECT().Scan(destinations(4)...).Return(scanErr)
	mockScheduleRows.EXPECT().Close()

	places, err := repository.FindCandidates(context.Background(), generate_route_service.FindCandidatesCriteria{})

	require.ErrorIs(t, err, scanErr)
	require.ErrorContains(t, err, "scan opening hours")
	assert.Nil(t, places)
}

func TestFindCandidates_OpeningHoursRowsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	expectOperationTimeout(mockPool)
	mockScheduleRows := mocks.NewMockRows(ctrl)
	repository := NewGenerateRouteRepository(mockPool)
	rowsErr := errors.New("opening hours rows failed")

	placeRowExpectation(t, mockPool)
	mockPool.EXPECT().
		Query(gomock.Any(), queryGetOpeningHours, int64(1)).
		Return(mockScheduleRows, nil)
	mockScheduleRows.EXPECT().Next().Return(false)
	mockScheduleRows.EXPECT().Err().Return(rowsErr)
	mockScheduleRows.EXPECT().Close()

	places, err := repository.FindCandidates(context.Background(), generate_route_service.FindCandidatesCriteria{})

	require.ErrorIs(t, err, rowsErr)
	require.ErrorContains(t, err, "iterate opening hours")
	assert.Nil(t, places)
}

func TestFindCandidates_ExceptionsQueryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	expectOperationTimeout(mockPool)
	mockScheduleRows := mocks.NewMockRows(ctrl)
	repository := NewGenerateRouteRepository(mockPool)
	queryErr := errors.New("exceptions query failed")

	placeRowExpectation(t, mockPool)
	mockPool.EXPECT().
		Query(gomock.Any(), queryGetOpeningHours, int64(1)).
		Return(mockScheduleRows, nil)
	mockScheduleRows.EXPECT().Next().Return(false)
	mockScheduleRows.EXPECT().Err().Return(nil)
	mockScheduleRows.EXPECT().Close()
	mockPool.EXPECT().
		Query(gomock.Any(), queryGetOpeningHoursExceptions, int64(1), gomock.Any()).
		Return(nil, queryErr)

	places, err := repository.FindCandidates(context.Background(), generate_route_service.FindCandidatesCriteria{})

	require.ErrorIs(t, err, queryErr)
	require.ErrorContains(t, err, "get opening hours exceptions for place")
	assert.Nil(t, places)
}

func TestFindCandidates_ExceptionsScanError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	expectOperationTimeout(mockPool)
	mockScheduleRows := mocks.NewMockRows(ctrl)
	mockExceptionRows := mocks.NewMockRows(ctrl)
	repository := NewGenerateRouteRepository(mockPool)
	scanErr := errors.New("exception scan failed")

	placeRowExpectation(t, mockPool)
	mockPool.EXPECT().
		Query(gomock.Any(), queryGetOpeningHours, int64(1)).
		Return(mockScheduleRows, nil)
	mockScheduleRows.EXPECT().Next().Return(false)
	mockScheduleRows.EXPECT().Err().Return(nil)
	mockScheduleRows.EXPECT().Close()
	mockPool.EXPECT().
		Query(gomock.Any(), queryGetOpeningHoursExceptions, int64(1), gomock.Any()).
		Return(mockExceptionRows, nil)
	mockExceptionRows.EXPECT().Next().Return(true)
	mockExceptionRows.EXPECT().Scan(destinations(4)...).Return(scanErr)
	mockExceptionRows.EXPECT().Close()

	places, err := repository.FindCandidates(context.Background(), generate_route_service.FindCandidatesCriteria{})

	require.ErrorIs(t, err, scanErr)
	require.ErrorContains(t, err, "scan opening hours exception")
	assert.Nil(t, places)
}

func TestFindCandidates_ExceptionsRowsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	expectOperationTimeout(mockPool)
	mockScheduleRows := mocks.NewMockRows(ctrl)
	mockExceptionRows := mocks.NewMockRows(ctrl)
	repository := NewGenerateRouteRepository(mockPool)
	rowsErr := errors.New("exception rows failed")

	placeRowExpectation(t, mockPool)
	mockPool.EXPECT().
		Query(gomock.Any(), queryGetOpeningHours, int64(1)).
		Return(mockScheduleRows, nil)
	mockScheduleRows.EXPECT().Next().Return(false)
	mockScheduleRows.EXPECT().Err().Return(nil)
	mockScheduleRows.EXPECT().Close()
	mockPool.EXPECT().
		Query(gomock.Any(), queryGetOpeningHoursExceptions, int64(1), gomock.Any()).
		Return(mockExceptionRows, nil)
	mockExceptionRows.EXPECT().Next().Return(false)
	mockExceptionRows.EXPECT().Err().Return(rowsErr)
	mockExceptionRows.EXPECT().Close()

	places, err := repository.FindCandidates(context.Background(), generate_route_service.FindCandidatesCriteria{})

	require.ErrorIs(t, err, rowsErr)
	require.ErrorContains(t, err, "iterate opening hours exceptions")
	assert.Nil(t, places)
}

func TestFindCandidates_OpeningHoursRowsErrNoRowsIsIgnored(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	expectOperationTimeout(mockPool)
	mockScheduleRows := mocks.NewMockRows(ctrl)
	mockExceptionRows := mocks.NewMockRows(ctrl)
	repository := NewGenerateRouteRepository(mockPool)

	placeRowExpectation(t, mockPool)
	mockPool.EXPECT().
		Query(gomock.Any(), queryGetOpeningHours, int64(1)).
		Return(mockScheduleRows, nil)
	mockScheduleRows.EXPECT().Next().Return(false)
	mockScheduleRows.EXPECT().Err().Return(pgx.ErrNoRows)
	mockScheduleRows.EXPECT().Close()
	mockPool.EXPECT().
		Query(gomock.Any(), queryGetOpeningHoursExceptions, int64(1), gomock.Any()).
		Return(mockExceptionRows, nil)
	mockExceptionRows.EXPECT().Next().Return(false)
	mockExceptionRows.EXPECT().Err().Return(pgx.ErrNoRows)
	mockExceptionRows.EXPECT().Close()

	places, err := repository.FindCandidates(context.Background(), generate_route_service.FindCandidatesCriteria{})

	require.NoError(t, err)
	require.Len(t, places, 1)
	assert.Empty(t, places[0].Schedule)
	assert.Empty(t, places[0].Exceptions)
}
