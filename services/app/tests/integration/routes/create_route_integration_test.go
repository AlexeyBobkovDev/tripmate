//go:build integration

package routes_integration_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	route_generator_api_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/api/v1"
	route_generator_common_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/common/v1"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/testutils"
)

func TestRoutesService_CreateRoute_Integration_Success(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)
	trip := createTestTrip(t, ctx, user.ID, "Create route integration test")

	createdRoute, err := testDeps.routesService.CreateRoute(ctx, user.ID, trip.ID)
	require.NoError(t, err)
	require.NotNil(t, createdRoute)

	expectedGeneratedRoute := testutils.RouteGeneratorResponseTest(trip.StartDate)
	assertRouteMatchesGenerated(t, expectedGeneratedRoute, createdRoute, trip)

	retrievedRoute, err := testDeps.routesService.GetRoute(ctx, trip.ID, createdRoute.ID)
	require.NoError(t, err)
	require.NotNil(t, retrievedRoute)

	assert.Equal(t, createdRoute.ID, retrievedRoute.ID)
	assertRouteMatchesGenerated(t, expectedGeneratedRoute, retrievedRoute, trip)
}

func TestRoutesService_CreateRoute_Integration_InvalidOwnerID(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	createdRoute, err := testDeps.routesService.CreateRoute(ctx, -1, 1)

	require.ErrorIs(t, err, core_errors.ErrBadRequest)
	require.Nil(t, createdRoute)
}

func TestRoutesService_CreateRoute_Integration_InvalidTripID(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)

	createdRoute, err := testDeps.routesService.CreateRoute(ctx, user.ID, -1)

	require.ErrorIs(t, err, core_errors.ErrBadRequest)
	require.Nil(t, createdRoute)
}

func TestRoutesService_CreateRoute_Integration_TripNotFound(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)

	createdRoute, err := testDeps.routesService.CreateRoute(ctx, user.ID, 2_000_000_000)

	require.ErrorIs(t, err, core_errors.ErrNotFound)
	require.Nil(t, createdRoute)
}

func TestRoutesService_CreateRoute_Integration_WrongOwner(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	owner := createTestUser(t, ctx)
	anotherUser := createTestUser(t, ctx)
	trip := createTestTrip(t, ctx, owner.ID, "Route wrong owner integration test")

	createdRoute, err := testDeps.routesService.CreateRoute(ctx, anotherUser.ID, trip.ID)

	require.ErrorIs(t, err, core_errors.ErrNotFound)
	require.Nil(t, createdRoute)
}

func TestRoutesService_CreateRoute_Integration_GeneratorFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)
	trip := createTestTrip(t, ctx, user.ID, "Route generator failure integration test")

	generatorErr := errors.New("route generator is unavailable")
	setGenerateRouteFunc(t, func(
		ctx context.Context,
		in *route_generator_api_v1.GenerateRouteRequest,
		opts ...grpc.CallOption,
	) (*route_generator_api_v1.GenerateRouteResponse, error) {
		return nil, generatorErr
	})

	createdRoute, err := testDeps.routesService.CreateRoute(ctx, user.ID, trip.ID)

	require.ErrorIs(t, err, generatorErr)
	require.Nil(t, createdRoute)
}

func TestRoutesService_CreateRoute_Integration_GeneratorReceivesTrip(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)
	trip := createTestTrip(t, ctx, user.ID, "Route generator request integration test")

	var actualRequest *route_generator_api_v1.GenerateRouteRequest
	setGenerateRouteFunc(t, func(
		ctx context.Context,
		in *route_generator_api_v1.GenerateRouteRequest,
		opts ...grpc.CallOption,
	) (*route_generator_api_v1.GenerateRouteResponse, error) {
		actualRequest = in

		return testutils.RouteGeneratorResponseTest(in.StartDate.AsTime()), nil
	})

	createdRoute, err := testDeps.routesService.CreateRoute(ctx, user.ID, trip.ID)
	require.NoError(t, err)
	require.NotNil(t, createdRoute)

	require.NotNil(t, actualRequest)
	assert.Equal(t, trip.Name, actualRequest.Name)
	assert.Equal(t, trip.PlanningArea, actualRequest.PlanningArea)
	assert.Equal(t, trip.StartCoordinates.Latitude, actualRequest.StartCoordinates.Latitude)
	assert.Equal(t, trip.StartCoordinates.Longitude, actualRequest.StartCoordinates.Longitude)
	assert.True(t, trip.StartDate.Equal(actualRequest.StartDate.AsTime()))
	assert.True(t, trip.EndDate.Equal(actualRequest.EndDate.AsTime()))
	assert.Equal(t, trip.Budget.AmountMinorUnits, actualRequest.Budget.AmountMinorUnits)
	assert.Equal(t, trip.Budget.Currency, actualRequest.Budget.Currency)
	assert.Equal(t, len(trip.Interests), len(actualRequest.Interests))
	assert.Equal(t, trip.TimeZone, actualRequest.TimeZone)
}

func openingHoursDate(t *testing.T, tripStartDate time.Time) time.Time {
	t.Helper()

	return time.Date(
		tripStartDate.Year(),
		tripStartDate.Month(),
		tripStartDate.Day(),
		0, 0, 0, 0,
		time.UTC,
	)
}

// Regression guard for T11: createOpeningHoursQuery must bind is_closed and
// return it, otherwise a route stop with working hours cannot be persisted.
// This test drives the real repository and PostgreSQL.
func TestRoutesService_CreateRoute_Integration_PersistsOpenWorkingHours(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)
	trip := createTestTrip(t, ctx, user.ID, "Route open working hours integration test")

	opensAt := int32(9 * 60)
	closesAt := int32(18 * 60)
	setGenerateRouteFunc(t, func(
		ctx context.Context,
		in *route_generator_api_v1.GenerateRouteRequest,
		opts ...grpc.CallOption,
	) (*route_generator_api_v1.GenerateRouteResponse, error) {
		response := testutils.RouteGeneratorResponseTest(in.StartDate.AsTime())
		response.Days[0].Stops[0].WorkingHours = []*route_generator_common_v1.WorkingHours{
			{
				Date:     timestamppb.New(openingHoursDate(t, in.StartDate.AsTime())),
				OpensAt:  &opensAt,
				ClosesAt: &closesAt,
			},
		}

		return response, nil
	})

	createdRoute, err := testDeps.routesService.CreateRoute(ctx, user.ID, trip.ID)

	require.NoError(t, err)
	require.NotNil(t, createdRoute)
	require.Len(t, createdRoute.Days, 1)
	require.Len(t, createdRoute.Days[0].Stops, 2)

	stop := createdRoute.Days[0].Stops[0]
	require.Len(t, stop.WorkingHours, 1)
	require.NotNil(t, stop.WorkingHours[0].OpensAt)
	require.NotNil(t, stop.WorkingHours[0].ClosesAt)
	assert.Equal(t, 9*60, *stop.WorkingHours[0].OpensAt)
	assert.Equal(t, 18*60, *stop.WorkingHours[0].ClosesAt)
	assert.False(t, stop.WorkingHours[0].IsClosed)

	var (
		persistedOpensAt  *int
		persistedClosesAt *int
		persistedIsClosed bool
	)
	err = testDeps.pool.QueryRow(
		ctx,
		`SELECT opens_at, closes_at, is_closed
		 FROM app.opening_hours
		 WHERE route_stop_id = $1`,
		stop.ID,
	).Scan(&persistedOpensAt, &persistedClosesAt, &persistedIsClosed)
	require.NoError(t, err)
	require.NotNil(t, persistedOpensAt)
	require.NotNil(t, persistedClosesAt)
	assert.Equal(t, 9*60, *persistedOpensAt)
	assert.Equal(t, 18*60, *persistedClosesAt)
	assert.False(t, persistedIsClosed)
}

// BUG(T12): workingHoursDomainFromDTO only copies entries where both opens_at
// and closes_at are set. A closed day (both NULL, is_closed = true) is silently
// turned into an empty WorkingHours and is then either dropped or rejected by
// the database CHECK constraint.
func TestRoutesService_CreateRoute_Integration_PersistsClosedWorkingHours_Bug12(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)
	trip := createTestTrip(t, ctx, user.ID, "Route closed working hours integration test")

	setGenerateRouteFunc(t, func(
		ctx context.Context,
		in *route_generator_api_v1.GenerateRouteRequest,
		opts ...grpc.CallOption,
	) (*route_generator_api_v1.GenerateRouteResponse, error) {
		response := testutils.RouteGeneratorResponseTest(in.StartDate.AsTime())
		response.Days[0].Stops[0].WorkingHours = []*route_generator_common_v1.WorkingHours{
			{
				Date:     timestamppb.New(openingHoursDate(t, in.StartDate.AsTime())),
				IsClosed: true,
			},
		}

		return response, nil
	})

	createdRoute, err := testDeps.routesService.CreateRoute(ctx, user.ID, trip.ID)

	require.NoError(t, err)
	require.NotNil(t, createdRoute)
	require.Len(t, createdRoute.Days, 1)
	require.Len(t, createdRoute.Days[0].Stops, 2)

	stop := createdRoute.Days[0].Stops[0]
	require.Len(t, stop.WorkingHours, 1, "a closed day must not be dropped")
	assert.True(t, stop.WorkingHours[0].IsClosed)
	assert.Nil(t, stop.WorkingHours[0].OpensAt)
	assert.Nil(t, stop.WorkingHours[0].ClosesAt)

	var (
		persistedOpensAt  *int
		persistedClosesAt *int
		persistedIsClosed bool
	)
	err = testDeps.pool.QueryRow(
		ctx,
		`SELECT opens_at, closes_at, is_closed
		 FROM app.opening_hours
		 WHERE route_stop_id = $1`,
		stop.ID,
	).Scan(&persistedOpensAt, &persistedClosesAt, &persistedIsClosed)
	require.NoError(t, err)
	assert.Nil(t, persistedOpensAt)
	assert.Nil(t, persistedClosesAt)
	assert.True(t, persistedIsClosed)
}

// route_stops has CHECK constraints for latitude and longitude. They are the
// last line of defense for malformed generated data, so out-of-range values
// must be rejected by PostgreSQL.
func TestRoutesRepository_CreateRoute_Integration_RejectsOutOfRangeCoordinates(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)
	trip := createTestTrip(t, ctx, user.ID, "Route invalid coordinates integration test")

	createdRoute, err := testDeps.routesRepository.CreateRoute(
		ctx,
		user.ID,
		trip,
		&domain.RouteCreate{
			Status: domain.RouteStatusGenerated,
			Days: []domain.RouteDay{
				{
					Date:      trip.StartDate,
					DayNumber: 1,
					Stops: []domain.RouteStop{
						{
							PlaceID:              1,
							Position:             1,
							Name:                 "Out of range coordinates",
							Description:          "Description",
							Categories:           []domain.Category{domain.CategoryMuseum},
							Interests:            []domain.Interest{domain.InterestHistory},
							Address:              "Address",
							VisitDurationMinutes: 60,
							OpeningHoursStatus:   domain.OpeningHoursStatusUnrestricted,
							Coordinates:          domain.Coordinates{Latitude: 100, Longitude: 200},
							ArrivalTime:          trip.StartDate,
							DepartureTime:        trip.StartDate.Add(time.Hour),
						},
					},
				},
			},
		},
	)

	require.Error(t, err, "out-of-range coordinates must be rejected by the database")
	assert.Nil(t, createdRoute)
}
