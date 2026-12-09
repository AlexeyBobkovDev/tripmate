//go:build e2e

package routes_e2e_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	route_generator_api_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/api/v1"
	route_generator_common_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/common/v1"
	routes_transport_http "github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/routes/transport/http"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/testutils"
)

func TestRoutesTransportHTTP_CreateRoute_E2E_Success(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)
	trip := createTrip(t, ctx, user.ID, "Create route E2E test")

	createdRoute := createRoute(t, ctx, user.ID, trip.ID)

	generatedRoute := expectedGeneratedRoute(trip)
	assertRouteResponseMatchesGenerated(t, generatedRoute, createdRoute, trip)

	retrievedRoute, statusCode := getRoute(t, ctx, trip.ID, createdRoute.ID)
	require.Equal(t, http.StatusOK, statusCode)
	require.NotNil(t, retrievedRoute)

	assert.Equal(t, createdRoute.ID, retrievedRoute.ID)
	assertRouteResponseMatchesGenerated(t, generatedRoute, retrievedRoute, trip)
}

func TestRoutesTransportHTTP_CreateRoute_E2E_InvalidOwnerID(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)
	trip := createTrip(t, ctx, user.ID, "Create route invalid owner E2E test")

	invalidOwnerIDs := []string{"abc", "0", "-1"}

	for _, ownerID := range invalidOwnerIDs {
		t.Run(ownerID, func(t *testing.T) {
			response := doRequest(
				t,
				ctx,
				http.MethodPost,
				fmt.Sprintf("%s/routes/%s/%d", baseURL, ownerID, trip.ID),
				nil,
			)
			defer response.Body.Close()

			assert.Equal(t, http.StatusBadRequest, response.StatusCode)
		})
	}
}

func TestRoutesTransportHTTP_CreateRoute_E2E_InvalidTripID(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)

	invalidTripIDs := []string{"abc", "0", "-1"}

	for _, tripID := range invalidTripIDs {
		t.Run(tripID, func(t *testing.T) {
			response := doRequest(
				t,
				ctx,
				http.MethodPost,
				fmt.Sprintf("%s/routes/%d/%s", baseURL, user.ID, tripID),
				nil,
			)
			defer response.Body.Close()

			assert.Equal(t, http.StatusBadRequest, response.StatusCode)
		})
	}
}

func TestRoutesTransportHTTP_CreateRoute_E2E_TripNotFound(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)

	response := doRequest(
		t,
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/routes/%d/%d", baseURL, user.ID, 2_000_000_000),
		nil,
	)
	defer response.Body.Close()

	assert.Equal(t, http.StatusNotFound, response.StatusCode)
}

func TestRoutesTransportHTTP_CreateRoute_E2E_WrongOwner(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	owner := createTestUser(t, ctx)
	anotherUser := createTestUser(t, ctx)
	trip := createTrip(t, ctx, owner.ID, "Create route wrong owner E2E test")

	response := doRequest(
		t,
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/routes/%d/%d", baseURL, anotherUser.ID, trip.ID),
		nil,
	)
	defer response.Body.Close()

	assert.Equal(t, http.StatusNotFound, response.StatusCode)
}

func TestRoutesTransportHTTP_CreateRoute_E2E_GeneratorFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)
	trip := createTrip(t, ctx, user.ID, "Create route generator failure E2E test")

	setGenerateRouteError(t, errors.New("route generator is unavailable"))

	response := doRequest(
		t,
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/routes/%d/%d", baseURL, user.ID, trip.ID),
		nil,
	)
	defer response.Body.Close()

	assert.Equal(t, http.StatusInternalServerError, response.StatusCode)
}

func TestRoutesTransportHTTP_CreateRoute_E2E_GeneratorReturnsInvalidRoute(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)
	trip := createTrip(t, ctx, user.ID, "Create route invalid generated route E2E test")

	restore := testRouteGeneratorServer.setGenerateRouteFunc(func(
		ctx context.Context,
		request *route_generator_api_v1.GenerateRouteRequest,
	) (*route_generator_api_v1.GenerateRouteResponse, error) {
		return &route_generator_api_v1.GenerateRouteResponse{}, nil
	})
	t.Cleanup(restore)

	response := doRequest(
		t,
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/routes/%d/%d", baseURL, user.ID, trip.ID),
		nil,
	)
	defer response.Body.Close()

	assert.Equal(t, http.StatusInternalServerError, response.StatusCode)

	routes, statusCode := getRoutes(t, ctx, trip.ID)
	require.Equal(t, http.StatusOK, statusCode)
	assert.Empty(t, routes)
}

// TripMate is a one-day-trip product, so a two-day generator response must be
// rejected and must not leave a route behind. The generator is an upstream
// dependency, so its invalid response is an internal error (500), consistent
// with the other invalid-generator-response test.
func TestRoutesTransportHTTP_CreateRoute_E2E_RejectsMultiDayGeneratedRoute(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)
	trip := createTrip(t, ctx, user.ID, "Create route multi-day E2E test")

	restore := testRouteGeneratorServer.setGenerateRouteFunc(func(
		ctx context.Context,
		request *route_generator_api_v1.GenerateRouteRequest,
	) (*route_generator_api_v1.GenerateRouteResponse, error) {
		response := testutils.RouteGeneratorResponseTest(request.StartDate.AsTime())

		secondDay := proto.Clone(response.Days[0]).(*route_generator_api_v1.RouteDay)
		secondDay.Id = 2
		secondDay.DayNumber = 2
		secondDay.Date = timestamppb.New(response.Days[0].Date.AsTime().AddDate(0, 0, 1))
		response.Days = append(response.Days, secondDay)

		return response, nil
	})
	t.Cleanup(restore)

	response := doRequest(
		t,
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/routes/%d/%d", baseURL, user.ID, trip.ID),
		nil,
	)
	defer response.Body.Close()

	assert.Equal(t, http.StatusInternalServerError, response.StatusCode)

	routes, statusCode := getRoutes(t, ctx, trip.ID)
	require.Equal(t, http.StatusOK, statusCode)
	assert.Empty(t, routes, "a rejected multi-day route must not be persisted")
}

// BUG(T14): a closed working-hours entry loses its is_closed flag and later
// violates the opening_hours CHECK constraint, so a perfectly valid generated
// route cannot be saved.
func TestRoutesTransportHTTP_CreateRoute_E2E_PersistsClosedWorkingHours_Bug14(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user := createTestUser(t, ctx)
	trip := createTrip(t, ctx, user.ID, "Create route closed hours E2E test")

	restore := testRouteGeneratorServer.setGenerateRouteFunc(func(
		ctx context.Context,
		request *route_generator_api_v1.GenerateRouteRequest,
	) (*route_generator_api_v1.GenerateRouteResponse, error) {
		response := testutils.RouteGeneratorResponseTest(request.StartDate.AsTime())
		dayDate := response.Days[0].Date.AsTime()
		response.Days[0].Stops[0].WorkingHours = []*route_generator_common_v1.WorkingHours{
			{
				Date: timestamppb.New(time.Date(
					dayDate.Year(),
					dayDate.Month(),
					dayDate.Day(),
					0, 0, 0, 0,
					time.UTC,
				)),
				IsClosed: true,
			},
		}

		return response, nil
	})
	t.Cleanup(restore)

	response := doRequest(
		t,
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/routes/%d/%d", baseURL, user.ID, trip.ID),
		nil,
	)
	defer response.Body.Close()

	require.Equal(t, http.StatusCreated, response.StatusCode)

	var createdRoute routes_transport_http.RouteResponse
	require.NoError(t, json.NewDecoder(response.Body).Decode(&createdRoute))
	require.Len(t, createdRoute.Days, 1)
	require.Len(t, createdRoute.Days[0].Stops, 2)

	workingHours := createdRoute.Days[0].Stops[0].WorkingHours
	require.Len(t, workingHours, 1, "a closed day must not be dropped")
	assert.True(t, workingHours[0].IsClosed)
	assert.Nil(t, workingHours[0].OpensAt)
	assert.Nil(t, workingHours[0].ClosesAt)

	retrievedRoute, statusCode := getRoute(t, ctx, trip.ID, createdRoute.ID)
	require.Equal(t, http.StatusOK, statusCode)
	require.NotNil(t, retrievedRoute)
	require.Len(t, retrievedRoute.Days[0].Stops[0].WorkingHours, 1)
	assert.True(t, retrievedRoute.Days[0].Stops[0].WorkingHours[0].IsClosed)
}
