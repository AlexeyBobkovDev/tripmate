package routes_service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc"
	timestamppb "google.golang.org/protobuf/types/known/timestamppb"

	route_generator_api_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/api/v1"
	route_generator_common_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/common/v1"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/routes/service/mocks"
	trips_service "github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/trips/service"
	trips_mocks "github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/trips/service/mocks"
)

var (
	errGetTripError       = fmt.Errorf("failed to retrieve trip")
	errGenerateRouteError = fmt.Errorf("failed to generate route")
	errRepoError          = fmt.Errorf("database error")
)

type fakeRouteGeneratorClient struct {
	generateRouteRequest  *route_generator_api_v1.GenerateRouteRequest
	generateRouteResponse *route_generator_api_v1.GenerateRouteResponse
	generateRouteError    error
}

func (c *fakeRouteGeneratorClient) GenerateRoute(
	ctx context.Context,
	in *route_generator_api_v1.GenerateRouteRequest,
	opts ...grpc.CallOption,
) (*route_generator_api_v1.GenerateRouteResponse, error) {
	c.generateRouteRequest = in
	return c.generateRouteResponse, c.generateRouteError
}

func TestRoutesService_CreateRoute_InvalidIDs(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRoutesRepository := mocks.NewMockRoutesRepository(ctrl)
	mockTripsRepository := trips_mocks.NewMockTripsRepository(ctrl)
	mockGenerateRouteClient := &fakeRouteGeneratorClient{}
	tripsService := trips_service.NewTripsService(mockTripsRepository)
	routesService := NewRoutesService(mockRoutesRepository, tripsService, mockGenerateRouteClient)

	tests := []struct {
		name    string
		ownerID int64
		tripID  int64
	}{
		{name: "zero ownerID", ownerID: 0, tripID: 1},
		{name: "negative ownerID", ownerID: -1, tripID: 1},
		{name: "zero tripID", ownerID: 1, tripID: 0},
		{name: "negative tripID", ownerID: 1, tripID: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRoutesRepository.
				EXPECT().
				CreateRoute(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Times(0)

			returnedRoute, err := routesService.CreateRoute(t.Context(), tt.ownerID, tt.tripID)
			require.ErrorIs(t, err, core_errors.ErrBadRequest)
			assert.Nil(t, returnedRoute)
		})
	}
}

func TestRoutesService_CreateRoute_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRoutesRepository := mocks.NewMockRoutesRepository(ctrl)
	mockTripsRepository := trips_mocks.NewMockTripsRepository(ctrl)

	startDate := time.Now().Add(24 * time.Hour)
	endDate := startDate

	singleDayResponse := &route_generator_api_v1.GenerateRouteResponse{
		Status: route_generator_api_v1.RouteStatus_ROUTE_STATUS_GENERATED,
		Days: []*route_generator_api_v1.RouteDay{
			{
				Id:        1,
				Date:      timestamppb.New(startDate),
				DayNumber: 1,
				Stops: []*route_generator_api_v1.RouteStop{
					{
						PlaceId:              1,
						Position:             1,
						Name:                 "Stop",
						Description:          "Stop description",
						Address:              "Stop address",
						VisitDurationMinutes: 60,
						Coordinates: &route_generator_common_v1.Coordinates{
							Latitude:  55.7539,
							Longitude: 37.6208,
						},
						ArrivalTime:   timestamppb.New(startDate),
						DepartureTime: timestamppb.New(startDate.Add(time.Hour)),
					},
				},
			},
		},
	}
	mockGenerateRouteClient := &fakeRouteGeneratorClient{
		generateRouteResponse: singleDayResponse,
	}
	tripsService := trips_service.NewTripsService(mockTripsRepository)
	routesService := NewRoutesService(mockRoutesRepository, tripsService, mockGenerateRouteClient)

	trip := &domain.Trip{
		ID:           1,
		OwnerID:      1,
		Version:      1,
		Name:         "Trip to Moscow",
		PlanningArea: "Moscow",
		StartCoordinates: domain.Coordinates{
			Latitude:  55.7539,
			Longitude: 37.6208,
		},
		StartDate: startDate,
		EndDate:   endDate,
		DailySchedule: domain.DailySchedule{
			StartTime: domain.LocalTime("09:00"),
			EndTime:   domain.LocalTime("18:00"),
		},
		Budget: domain.Money{
			AmountMinorUnits: 1500000,
			Currency:         "RUB",
		},
		Interests: []domain.Interest{"history"},
		TimeZone:  "Europe/Moscow",
	}

	expectedRoute := &domain.Route{
		ID:          1,
		TripID:      1,
		TripVersion: 1,
		Version:     1,
		Status:      domain.RouteStatusGenerated,
		Days:        []domain.RouteDay{},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockTripsRepository.
		EXPECT().
		GetTrip(t.Context(), int64(1), int64(1)).
		Return(trip, nil)

	mockRoutesRepository.
		EXPECT().
		CreateRoute(gomock.Any(), int64(1), trip, gomock.Any()).
		Return(expectedRoute, nil)

	returnedRoute, err := routesService.CreateRoute(t.Context(), int64(1), int64(1))
	require.NoError(t, err)
	assert.Equal(t, expectedRoute, returnedRoute)

	require.NotNil(t, mockGenerateRouteClient.generateRouteRequest)
	assert.Equal(t, trip.Name, mockGenerateRouteClient.generateRouteRequest.Name)
	assert.Equal(t, trip.PlanningArea, mockGenerateRouteClient.generateRouteRequest.PlanningArea)
	assert.InDelta(t, trip.StartCoordinates.Latitude, mockGenerateRouteClient.generateRouteRequest.StartCoordinates.Latitude, 1e-6)
	assert.InDelta(t, trip.StartCoordinates.Longitude, mockGenerateRouteClient.generateRouteRequest.StartCoordinates.Longitude, 1e-6)
	assert.True(t, mockGenerateRouteClient.generateRouteRequest.StartDate.AsTime().Equal(trip.StartDate))
	assert.True(t, mockGenerateRouteClient.generateRouteRequest.EndDate.AsTime().Equal(trip.EndDate))
	assert.Equal(t, trip.Budget.AmountMinorUnits, mockGenerateRouteClient.generateRouteRequest.Budget.AmountMinorUnits)
	assert.Equal(t, trip.Budget.Currency, mockGenerateRouteClient.generateRouteRequest.Budget.Currency)
	require.Len(t, mockGenerateRouteClient.generateRouteRequest.Interests, len(trip.Interests))
	for ind := range trip.Interests {
		assert.Equal(t, route_generator_api_v1.Interest(ind+1), mockGenerateRouteClient.generateRouteRequest.Interests[ind])
	}
	assert.Equal(t, trip.TimeZone, mockGenerateRouteClient.generateRouteRequest.TimeZone)
}

func TestRoutesService_CreateRoute_GetTripError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRoutesRepository := mocks.NewMockRoutesRepository(ctrl)
	mockTripsRepository := trips_mocks.NewMockTripsRepository(ctrl)
	mockGenerateRouteClient := &fakeRouteGeneratorClient{}
	tripsService := trips_service.NewTripsService(mockTripsRepository)
	routesService := NewRoutesService(mockRoutesRepository, tripsService, mockGenerateRouteClient)

	getTripError := errGetTripError
	mockTripsRepository.
		EXPECT().
		GetTrip(t.Context(), int64(1), int64(1)).
		Return(nil, getTripError)

	returnedRoute, err := routesService.CreateRoute(t.Context(), int64(1), int64(1))
	require.Error(t, err)
	assert.Nil(t, returnedRoute)
}

func TestRoutesService_CreateRoute_GenerateRouteError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRoutesRepository := mocks.NewMockRoutesRepository(ctrl)
	mockTripsRepository := trips_mocks.NewMockTripsRepository(ctrl)
	mockGenerateRouteClient := &fakeRouteGeneratorClient{generateRouteError: errGenerateRouteError}
	tripsService := trips_service.NewTripsService(mockTripsRepository)
	routesService := NewRoutesService(mockRoutesRepository, tripsService, mockGenerateRouteClient)

	mockTripsRepository.
		EXPECT().
		GetTrip(t.Context(), int64(1), int64(1)).
		Return(&domain.Trip{ID: 1, OwnerID: 1, Version: 1, DailySchedule: domain.DailySchedule{StartTime: "09:00", EndTime: "18:00"}, Interests: []domain.Interest{"history"}}, nil)

	returnedRoute, err := routesService.CreateRoute(t.Context(), int64(1), int64(1))
	require.Error(t, err)
	assert.Nil(t, returnedRoute)
}

func TestRoutesService_CreateRoute_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRoutesRepository := mocks.NewMockRoutesRepository(ctrl)
	mockTripsRepository := trips_mocks.NewMockTripsRepository(ctrl)
	startDate := time.Now().Add(24 * time.Hour)
	mockGenerateRouteClient := &fakeRouteGeneratorClient{
		generateRouteResponse: &route_generator_api_v1.GenerateRouteResponse{
			Status: route_generator_api_v1.RouteStatus_ROUTE_STATUS_GENERATED,
			Days: []*route_generator_api_v1.RouteDay{
				{
					Id:        1,
					Date:      timestamppb.New(startDate),
					DayNumber: 1,
					Stops: []*route_generator_api_v1.RouteStop{
						{
							PlaceId:              1,
							Position:             1,
							Name:                 "Stop",
							Description:          "Stop description",
							Address:              "Stop address",
							VisitDurationMinutes: 60,
							Coordinates: &route_generator_common_v1.Coordinates{
								Latitude:  55.7539,
								Longitude: 37.6208,
							},
							ArrivalTime:   timestamppb.New(startDate),
							DepartureTime: timestamppb.New(startDate.Add(time.Hour)),
						},
					},
				},
			},
		},
	}
	tripsService := trips_service.NewTripsService(mockTripsRepository)
	routesService := NewRoutesService(mockRoutesRepository, tripsService, mockGenerateRouteClient)

	mockTripsRepository.
		EXPECT().
		GetTrip(t.Context(), int64(1), int64(1)).
		Return(&domain.Trip{ID: 1, OwnerID: 1, Version: 1, DailySchedule: domain.DailySchedule{StartTime: "09:00", EndTime: "18:00"}, Interests: []domain.Interest{"history"}}, nil)

	repoError := errRepoError
	mockRoutesRepository.
		EXPECT().
		CreateRoute(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil, repoError)

	returnedRoute, err := routesService.CreateRoute(t.Context(), int64(1), int64(1))
	require.ErrorIs(t, err, repoError)
	assert.Nil(t, returnedRoute)
}

// TripMate is a one-day-trip product, so a multi-day response from the route
// generator must be rejected before anything is persisted.
func TestRoutesService_CreateRoute_RejectsMultiDayGeneratedRoute(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRoutesRepository := mocks.NewMockRoutesRepository(ctrl)
	mockTripsRepository := trips_mocks.NewMockTripsRepository(ctrl)
	mockGenerateRouteClient := &fakeRouteGeneratorClient{
		generateRouteResponse: &route_generator_api_v1.GenerateRouteResponse{
			Status: route_generator_api_v1.RouteStatus_ROUTE_STATUS_GENERATED,
			Days: []*route_generator_api_v1.RouteDay{
				{Id: 1, DayNumber: 1},
				{Id: 2, DayNumber: 2},
			},
		},
	}
	tripsService := trips_service.NewTripsService(mockTripsRepository)
	routesService := NewRoutesService(mockRoutesRepository, tripsService, mockGenerateRouteClient)

	startDate := time.Now().Add(24 * time.Hour)
	mockTripsRepository.
		EXPECT().
		GetTrip(t.Context(), int64(1), int64(1)).
		Return(&domain.Trip{
			ID:        1,
			OwnerID:   1,
			Version:   1,
			StartDate: startDate,
			EndDate:   startDate,
			Interests: []domain.Interest{"history"},
		}, nil)

	// A rejected route must never reach persistence.
	mockRoutesRepository.
		EXPECT().
		CreateRoute(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Times(0)

	returnedRoute, err := routesService.CreateRoute(t.Context(), int64(1), int64(1))

	require.Error(t, err, "a two-day generated route must be rejected for a one-day-trip product")
	assert.Nil(t, returnedRoute)
}

// A generator client that returns (nil, nil) must yield a descriptive error
// instead of a panic in routeDomainFromDTO.
func TestRoutesService_CreateRoute_RejectsNilGeneratedRoute(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRoutesRepository := mocks.NewMockRoutesRepository(ctrl)
	mockTripsRepository := trips_mocks.NewMockTripsRepository(ctrl)
	mockGenerateRouteClient := &fakeRouteGeneratorClient{
		generateRouteResponse: nil,
	}
	tripsService := trips_service.NewTripsService(mockTripsRepository)
	routesService := NewRoutesService(mockRoutesRepository, tripsService, mockGenerateRouteClient)

	mockTripsRepository.
		EXPECT().
		GetTrip(t.Context(), int64(1), int64(1)).
		Return(&domain.Trip{ID: 1, OwnerID: 1, Version: 1, DailySchedule: domain.DailySchedule{StartTime: "09:00", EndTime: "18:00"}, Interests: []domain.Interest{"history"}}, nil)

	var (
		returnedRoute *domain.Route
		err           error
	)
	require.NotPanics(t, func() {
		returnedRoute, err = routesService.CreateRoute(t.Context(), int64(1), int64(1))
	}, "a nil generator response must be an error, not a panic")

	require.Error(t, err)
	assert.Nil(t, returnedRoute)
}

// A generator response without days must be rejected: TripMate needs exactly
// one generated day per trip.
func TestRoutesService_CreateRoute_RejectsZeroDayGeneratedRoute(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRoutesRepository := mocks.NewMockRoutesRepository(ctrl)
	mockTripsRepository := trips_mocks.NewMockTripsRepository(ctrl)
	mockGenerateRouteClient := &fakeRouteGeneratorClient{
		generateRouteResponse: &route_generator_api_v1.GenerateRouteResponse{
			Status: route_generator_api_v1.RouteStatus_ROUTE_STATUS_GENERATED,
			Days:   nil,
		},
	}
	tripsService := trips_service.NewTripsService(mockTripsRepository)
	routesService := NewRoutesService(mockRoutesRepository, tripsService, mockGenerateRouteClient)

	startDate := time.Now().Add(24 * time.Hour)
	mockTripsRepository.
		EXPECT().
		GetTrip(t.Context(), int64(1), int64(1)).
		Return(&domain.Trip{
			ID:        1,
			OwnerID:   1,
			Version:   1,
			StartDate: startDate,
			EndDate:   startDate,
			Interests: []domain.Interest{"history"},
		}, nil)

	mockRoutesRepository.
		EXPECT().
		CreateRoute(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Times(0)

	returnedRoute, err := routesService.CreateRoute(t.Context(), int64(1), int64(1))

	require.Error(t, err, "a route without days must be rejected")
	assert.Nil(t, returnedRoute)
}

// A generated route whose only day has no stops is not a valid itinerary and
// must not be persisted.
func TestRoutesService_CreateRoute_RejectsDayWithoutStops(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRoutesRepository := mocks.NewMockRoutesRepository(ctrl)
	mockTripsRepository := trips_mocks.NewMockTripsRepository(ctrl)
	mockGenerateRouteClient := &fakeRouteGeneratorClient{
		generateRouteResponse: &route_generator_api_v1.GenerateRouteResponse{
			Status: route_generator_api_v1.RouteStatus_ROUTE_STATUS_GENERATED,
			Days: []*route_generator_api_v1.RouteDay{
				{Id: 1, DayNumber: 1},
			},
		},
	}
	tripsService := trips_service.NewTripsService(mockTripsRepository)
	routesService := NewRoutesService(mockRoutesRepository, tripsService, mockGenerateRouteClient)

	startDate := time.Now().Add(24 * time.Hour)
	mockTripsRepository.
		EXPECT().
		GetTrip(t.Context(), int64(1), int64(1)).
		Return(&domain.Trip{
			ID:        1,
			OwnerID:   1,
			Version:   1,
			StartDate: startDate,
			EndDate:   startDate,
			Interests: []domain.Interest{"history"},
		}, nil)

	mockRoutesRepository.
		EXPECT().
		CreateRoute(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Times(0)

	returnedRoute, err := routesService.CreateRoute(t.Context(), int64(1), int64(1))

	require.Error(t, err, "a day without stops must be rejected")
	assert.Nil(t, returnedRoute)
}

// TestRoutesService_CreateRoute_RejectsDayWithoutStops_RealTrip is the same
// intent as the test above, but with a trip that can actually be converted to a
// gRPC request. The test above passes for the wrong reason: its trip has no
// daily schedule, so tripDomainToDTO fails before the generated route is even
// examined. Here the generator response reaches the persistence boundary and is
// stored even though its only day has no stops - the converted route is never
// validated (the validation call in CreateRoute is commented out).
func TestRoutesService_CreateRoute_RejectsDayWithoutStops_RealTrip(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRoutesRepository := mocks.NewMockRoutesRepository(ctrl)
	mockTripsRepository := trips_mocks.NewMockTripsRepository(ctrl)
	mockGenerateRouteClient := &fakeRouteGeneratorClient{
		generateRouteResponse: &route_generator_api_v1.GenerateRouteResponse{
			Status: route_generator_api_v1.RouteStatus_ROUTE_STATUS_GENERATED,
			Days: []*route_generator_api_v1.RouteDay{
				{Id: 1, DayNumber: 1},
			},
		},
	}
	tripsService := trips_service.NewTripsService(mockTripsRepository)
	routesService := NewRoutesService(mockRoutesRepository, tripsService, mockGenerateRouteClient)

	startDate := time.Now().Add(24 * time.Hour)
	mockTripsRepository.
		EXPECT().
		GetTrip(gomock.Any(), int64(1), int64(1)).
		Return(&domain.Trip{
			ID:            1,
			OwnerID:       1,
			Version:       1,
			StartDate:     startDate,
			EndDate:       startDate,
			DailySchedule: domain.DailySchedule{StartTime: "09:00", EndTime: "18:00"},
			Interests:     []domain.Interest{"history"},
		}, nil)

	mockRoutesRepository.
		EXPECT().
		CreateRoute(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Times(0)

	returnedRoute, err := routesService.CreateRoute(t.Context(), int64(1), int64(1))

	require.Error(t, err, "a generated day without stops must be rejected")
	assert.Nil(t, returnedRoute)
}
