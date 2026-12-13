// The test lives in an external test package: the generated mocks import this
// package, so an in-package test importing mocks would form an import cycle.
package transport_grpc_generate_route_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	route_generator_api_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/api/v1"
	route_generator_common_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/common/v1"
	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
	core_interceptor "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/transport/grpc/interceptors"
	transport_grpc_generate_route "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/transport/grpc"
	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/transport/grpc/mocks"
)

func newTripRequest() *route_generator_api_v1.GenerateRouteRequest {
	startDate := time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)
	endDate := startDate
	return &route_generator_api_v1.GenerateRouteRequest{
		Name:             "Trip to Moscow",
		PlanningArea:     "Moscow",
		StartCoordinates: &route_generator_common_v1.Coordinates{Latitude: 55.7539, Longitude: 37.6208},
		StartDate:        timestamppb.New(startDate),
		EndDate:          timestamppb.New(endDate),
		DailySchedule: &route_generator_common_v1.DailySchedule{
			StartTime: timestamppb.New(startDate),
			EndTime:   timestamppb.New(endDate),
		},
		Budget: &route_generator_common_v1.Money{AmountMinorUnits: 1500000, Currency: "RUB"},
		Interests: []route_generator_api_v1.Interest{
			route_generator_api_v1.Interest_INTEREST_HISTORY,
		},
		TimeZone: "Europe/Moscow",
	}
}

func TestGenerateRouteGRPCTransport_GenerateRoute(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		mockService := mocks.NewMockGenerateRouteService(ctrl)
		mockService.EXPECT().
			GenerateRoute(gomock.Any(), gomock.Any()).
			DoAndReturn(func(ctx context.Context, trip *domain.Trip) (*domain.Route, error) {
				require.NotNil(t, trip)
				require.NotZero(t, trip.StartDate)
				return &domain.Route{
					Status: domain.RouteStatusGenerated,
					Days: []domain.RouteDay{
						{
							ID:        1,
							Date:      trip.StartDate,
							DayNumber: 1,
							Stops: []domain.RouteStop{
								{
									PlaceID:       1,
									Position:      1,
									Name:          "Kremlin",
									Description:   "Kremlin",
									Coordinates:   domain.Coordinates{Latitude: 56.07981, Longitude: 46.192347},
									ArrivalTime:   trip.StartDate.Add(2 * time.Hour),
									DepartureTime: trip.StartDate.Add(3 * time.Hour),
								},
							},
							Legs: []domain.RouteLeg{
								{
									ID:         1,
									FromStopID: 1,
									ToStopID:   2,
									TravelMode: domain.TravelModeWalking,
									Distance:   1000,
									Duration:   7200 * time.Second,
								},
							},
						},
					},
				}, nil
			})
		transport := transport_grpc_generate_route.NewGenerateRouteServer(mockService)

		response, err := transport.GenerateRoute(context.Background(), newTripRequest())
		require.NoError(t, err)
		require.NotNil(t, response)

		assert.Equal(t, route_generator_api_v1.RouteStatus_ROUTE_STATUS_GENERATED, response.Status)
		require.Len(t, response.Days, 1)
		require.Len(t, response.Days[0].Stops, 1)
		require.Len(t, response.Days[0].Legs, 1)
	})

	t.Run("service invalid argument error is propagated", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		mockService := mocks.NewMockGenerateRouteService(ctrl)
		mockService.EXPECT().
			GenerateRoute(gomock.Any(), gomock.Any()).
			Return(nil, status.Error(codes.InvalidArgument, "invalid trip data"))
		transport := transport_grpc_generate_route.NewGenerateRouteServer(mockService)

		response, err := transport.GenerateRoute(context.Background(), newTripRequest())
		require.Error(t, err)
		require.Nil(t, response)
		require.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("service internal error is propagated", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		mockService := mocks.NewMockGenerateRouteService(ctrl)
		mockService.EXPECT().
			GenerateRoute(gomock.Any(), gomock.Any()).
			Return(nil, status.Error(codes.Internal, "failed to generate route"))
		transport := transport_grpc_generate_route.NewGenerateRouteServer(mockService)

		response, err := transport.GenerateRoute(context.Background(), newTripRequest())
		require.Error(t, err)
		require.Nil(t, response)
		require.Equal(t, codes.Internal, status.Code(err))
	})
}

// A route for the current day is a legitimate result (the trip start may be
// later today), but the day date is a calendar date built at midnight, while
// the response contract requires a timestamp strictly after now.
func TestGenerateRouteGRPCTransport_SameDayRouteIsAccepted(t *testing.T) {
	ctrl := gomock.NewController(t)

	now := time.Now()
	dayDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	stopStart := now.Add(time.Hour)
	generatedRoute := &domain.Route{
		Status: domain.RouteStatusGenerated,
		Days: []domain.RouteDay{{
			ID:        1,
			Date:      dayDate,
			DayNumber: 1,
			Stops: []domain.RouteStop{{
				PlaceID:              1,
				Position:             1,
				Name:                 "Museum",
				Description:          "Art museum",
				Categories:           []domain.Category{domain.CategoryMuseum},
				Interests:            []domain.Interest{domain.InterestHistory},
				Address:              "Museum st.",
				VisitDurationMinutes: 60,
				Coordinates:          domain.Coordinates{Latitude: 56.1, Longitude: 44.2},
				ArrivalTime:          stopStart,
				DepartureTime:        stopStart.Add(time.Hour),
			}},
			Legs: []domain.RouteLeg{{
				ID:         1,
				FromStopID: 1,
				ToStopID:   2,
				TravelMode: domain.TravelModeWalking,
				Distance:   1000,
				Duration:   time.Hour,
			}},
		}},
	}

	mockService := mocks.NewMockGenerateRouteService(ctrl)
	mockService.EXPECT().
		GenerateRoute(gomock.Any(), gomock.Any()).
		Return(generatedRoute, nil)
	transport := transport_grpc_generate_route.NewGenerateRouteServer(mockService)

	request := newTripRequest()
	request.StartDate = timestamppb.New(now)
	request.EndDate = timestamppb.New(now)
	request.DailySchedule = &route_generator_common_v1.DailySchedule{
		StartTime: timestamppb.New(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)),
		EndTime:   timestamppb.New(time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 0, 0, time.UTC)),
	}

	response, err := runWithValidation(transport, request)

	require.NoError(t, err, "a route whose day is the current date must pass response validation")
	require.NotNil(t, response)
}

// A status error returned by the service already carries its gRPC code and
// message. Rebuilding it from err.Error() embeds the whole "rpc error: code =
// ... desc = ..." rendering into the client-facing message.
func TestGenerateRouteGRPCTransport_DoesNotDoubleWrapStatusErrors(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockService := mocks.NewMockGenerateRouteService(ctrl)
	mockService.EXPECT().
		GenerateRoute(gomock.Any(), gomock.Any()).
		Return(nil, status.Error(codes.InvalidArgument, "invalid trip data"))
	transport := transport_grpc_generate_route.NewGenerateRouteServer(mockService)

	response, err := transport.GenerateRoute(context.Background(), newTripRequest())

	require.Nil(t, response)
	require.Error(t, err)
	require.Equal(t, codes.InvalidArgument, status.Code(err))
	require.Equal(t, "invalid trip data", status.Convert(err).Message())
}

// runWithValidation exercises the request exactly as the production server does:
// the validation interceptor runs before the transport handler. Calling the bare
// handler (as the previous version of this test did) never validates anything and
// therefore could not prove that malformed requests are rejected.
func runWithValidation(
	transport *transport_grpc_generate_route.GenerateRouteGRPCTransport,
	request *route_generator_api_v1.GenerateRouteRequest,
) (any, error) {
	interceptor := core_interceptor.Validation()
	info := &grpc.UnaryServerInfo{
		FullMethod: "/tripmate.route_generator.api.v1.RouteGeneratorService/GenerateRoute",
	}
	handler := func(ctx context.Context, req any) (any, error) {
		generateRouteRequest, ok := req.(*route_generator_api_v1.GenerateRouteRequest)
		if !ok {
			return nil, status.Error(codes.Internal, "unexpected request type")
		}
		return transport.GenerateRoute(ctx, generateRouteRequest)
	}

	return interceptor(context.Background(), request, info, handler)
}

func TestGenerateRouteGRPCTransport_RejectsMissingMessageFields(t *testing.T) {
	t.Run("buf.validate rules are enforced before the service is called", func(t *testing.T) {
		tests := []struct {
			mutate func(*route_generator_api_v1.GenerateRouteRequest)
			name   string
		}{
			{
				name:   "empty trip name",
				mutate: func(request *route_generator_api_v1.GenerateRouteRequest) { request.Name = "" },
			},
			{
				name:   "empty planning area",
				mutate: func(request *route_generator_api_v1.GenerateRouteRequest) { request.PlanningArea = "" },
			},
			{
				name:   "no interests",
				mutate: func(request *route_generator_api_v1.GenerateRouteRequest) { request.Interests = nil },
			},
			{
				name:   "unsupported time zone",
				mutate: func(request *route_generator_api_v1.GenerateRouteRequest) { request.TimeZone = "Mars/Olympus" },
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				ctrl := gomock.NewController(t)

				// Times(0) fails the test via ctrl.Finish if the transport
				// calls the service for an invalid request.
				mockService := mocks.NewMockGenerateRouteService(ctrl)
				mockService.EXPECT().
					GenerateRoute(gomock.Any(), gomock.Any()).
					Times(0)
				transport := transport_grpc_generate_route.NewGenerateRouteServer(mockService)

				request := newTripRequest()
				tt.mutate(request)

				response, err := runWithValidation(transport, request)

				require.Nil(t, response)
				require.Error(t, err)
				require.Equal(t, codes.InvalidArgument, status.Code(err))
			})
		}
	})

	// BUG(T7): start_coordinates, daily_schedule and budget have no buf.validate
	// rules, so validation lets them through and convertTripDTOToDomain
	// dereferences nil. A malformed request must yield InvalidArgument, not a
	// panic (or an Internal error from the recovery interceptor).
	t.Run("missing nested messages are rejected instead of panicking", func(t *testing.T) {
		tests := []struct {
			mutate func(*route_generator_api_v1.GenerateRouteRequest)
			name   string
		}{
			{
				name:   "missing start coordinates",
				mutate: func(request *route_generator_api_v1.GenerateRouteRequest) { request.StartCoordinates = nil },
			},
			{
				name:   "missing daily schedule",
				mutate: func(request *route_generator_api_v1.GenerateRouteRequest) { request.DailySchedule = nil },
			},
			{
				name:   "missing budget",
				mutate: func(request *route_generator_api_v1.GenerateRouteRequest) { request.Budget = nil },
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				ctrl := gomock.NewController(t)

				// Times(0) fails the test via ctrl.Finish if the transport
				// calls the service for an invalid request.
				mockService := mocks.NewMockGenerateRouteService(ctrl)
				mockService.EXPECT().
					GenerateRoute(gomock.Any(), gomock.Any()).
					Times(0)
				transport := transport_grpc_generate_route.NewGenerateRouteServer(mockService)

				request := newTripRequest()
				tt.mutate(request)

				var (
					response any
					err      error
				)
				require.NotPanics(t, func() {
					response, err = runWithValidation(transport, request)
				}, "malformed requests must not panic the server")

				require.Nil(t, response)
				require.Error(t, err)
				require.Equal(t, codes.InvalidArgument, status.Code(err))
			})
		}
	})
}

// An absent Timestamp is a nil message, and (*timestamppb.Timestamp)(nil).AsTime()
// returns the Unix epoch - so a daily schedule without a start time silently
// becomes "00:00" and is accepted, as long as the end time is after midnight.
// A malformed request must be rejected by the validation interceptor instead.
func TestGenerateRouteGRPCTransport_RejectsDailyScheduleWithoutStartTime(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockService := mocks.NewMockGenerateRouteService(ctrl)
	mockService.EXPECT().
		GenerateRoute(gomock.Any(), gomock.Any()).
		Return(nil, status.Error(codes.Internal, "the service must not be reached"))
	transport := transport_grpc_generate_route.NewGenerateRouteServer(mockService)

	request := newTripRequest()
	request.DailySchedule = &route_generator_common_v1.DailySchedule{
		EndTime: timestamppb.New(time.Date(2030, time.May, 10, 18, 0, 0, 0, time.UTC)),
	}

	response, err := runWithValidation(transport, request)

	require.Nil(t, response)
	require.Equal(
		t,
		codes.InvalidArgument,
		status.Code(err),
		"a daily schedule without start_time must be rejected before the service is called",
	)
}
