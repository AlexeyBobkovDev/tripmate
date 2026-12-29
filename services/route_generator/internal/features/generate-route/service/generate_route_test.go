// The test lives in an external test package: the generated mocks import this
// package, so an in-package test importing mocks would form an import cycle.
package generate_route_service_test

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	core_consts "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/consts"
	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
	core_interceptor "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/transport/grpc/interceptors"
	generate_route_dto "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/dto"
	generate_route_service "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/service"
	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/service/mocks"
)

func fullWeekSchedule() []generate_route_dto.Schedule {
	schedule := make([]generate_route_dto.Schedule, 0, 7)
	for weekDay := 1; weekDay <= 7; weekDay++ {
		schedule = append(schedule, generate_route_dto.Schedule{
			WeekDayNumber: weekDay,
			OpensAt:       new(9),
			ClosesAt:      new(18),
		})
	}
	return schedule
}

// defaultCandidates returns the two-place fixture the repository fake used to
// return when no explicit candidates were configured for a test.
func defaultCandidates() []generate_route_dto.PlaceRecord {
	return []generate_route_dto.PlaceRecord{
		{
			ID:                   1,
			CityName:             "Nizhny Novgorod",
			Name:                 "Stop 1",
			Description:          "Stop 1 description",
			PlaceType:            domain.PlaceType(domain.PlaceTypeExterior),
			Categories:           []domain.Category{},
			Interests:            []domain.Interest{},
			Latitude:             55.7539,
			Longitude:            37.6208,
			Address:              "Some stop address",
			VisitDurationMinutes: 60,
			Status:               "open",
			OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
			Schedule:             fullWeekSchedule(),
		},
		{
			ID:                   2,
			CityName:             "Nizhny Novgorod",
			Name:                 "Stop 2",
			Description:          "Stop 2 description",
			PlaceType:            domain.PlaceType(domain.PlaceTypeExterior),
			Categories:           []domain.Category{},
			Interests:            []domain.Interest{},
			Latitude:             55.7539,
			Longitude:            37.6208,
			Address:              "Some stop address",
			VisitDurationMinutes: 60,
			Status:               "open",
			OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
			Schedule:             fullWeekSchedule(),
		},
	}
}

func newValidTrip() *domain.Trip {
	startDate := time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)
	return &domain.Trip{
		Name:             "Trip to Moscow",
		PlanningArea:     "Moscow",
		StartCoordinates: domain.Coordinates{Latitude: 55.7539, Longitude: 37.6208},
		StartDate:        startDate,
		EndDate:          startDate,
		DailySchedule:    domain.DailySchedule{StartTime: "09:00", EndTime: "18:00"},
		MealRequirements: []domain.MealRequirement{},
		Budget:           domain.Money{AmountMinorUnits: 1500000, Currency: "RUB"},
		Interests:        []domain.Interest{domain.InterestHistory},
		TimeZone:         "Europe/Moscow",
	}
}

func TestGenerateRouteService_GenerateRoute(t *testing.T) {
	tests := []struct {
		wantErr  error
		trip     *domain.Trip
		name     string
		wantCode codes.Code
	}{
		{
			name:     "valid trip",
			trip:     newValidTrip(),
			wantErr:  nil,
			wantCode: codes.OK,
		},
		{
			name:     "empty trip name",
			trip:     func() *domain.Trip { trip := newValidTrip(); trip.Name = ""; return trip }(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name:     "blank planning area",
			trip:     func() *domain.Trip { trip := newValidTrip(); trip.PlanningArea = "   "; return trip }(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "invalid start coordinates - latitude too high",
			trip: func() *domain.Trip {
				trip := newValidTrip()
				trip.StartCoordinates = domain.Coordinates{Latitude: 91, Longitude: 37.62}
				return trip
			}(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "invalid start coordinates - latitude too low",
			trip: func() *domain.Trip {
				trip := newValidTrip()
				trip.StartCoordinates = domain.Coordinates{Latitude: -91, Longitude: 37.62}
				return trip
			}(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "invalid start coordinates - longitude too high",
			trip: func() *domain.Trip {
				trip := newValidTrip()
				trip.StartCoordinates = domain.Coordinates{Latitude: 55.75, Longitude: 181}
				return trip
			}(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "invalid start coordinates - longitude too low",
			trip: func() *domain.Trip {
				trip := newValidTrip()
				trip.StartCoordinates = domain.Coordinates{Latitude: 55.75, Longitude: -181}
				return trip
			}(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "invalid start coordinates - NaN latitude",
			trip: func() *domain.Trip {
				trip := newValidTrip()
				trip.StartCoordinates = domain.Coordinates{Latitude: math.NaN(), Longitude: 37.62} // NaN
				return trip
			}(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "invalid start coordinates - infinity latitude",
			trip: func() *domain.Trip {
				trip := newValidTrip()
				trip.StartCoordinates = domain.Coordinates{Latitude: math.Inf(1), Longitude: 37.62} // +Inf
				return trip
			}(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name:     "zero trip start date",
			trip:     func() *domain.Trip { trip := newValidTrip(); trip.StartDate = time.Time{}; return trip }(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "past trip start date",
			trip: func() *domain.Trip {
				trip := newValidTrip()
				trip.StartDate = time.Now().Add(-24 * time.Hour)
				trip.EndDate = trip.StartDate
				return trip
			}(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "trip end date before start date",
			trip: func() *domain.Trip {
				trip := newValidTrip()
				trip.StartDate = time.Now().Add(48 * time.Hour)
				trip.EndDate = time.Now().Add(24 * time.Hour)
				return trip
			}(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "invalid daily schedule - start after end",
			trip: func() *domain.Trip {
				trip := newValidTrip()
				trip.DailySchedule = domain.DailySchedule{StartTime: "18:00", EndTime: "09:00"}
				return trip
			}(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "invalid meal requirement duration",
			trip: func() *domain.Trip {
				trip := newValidTrip()
				trip.MealRequirements = []domain.MealRequirement{{Type: domain.MealBreakfast, Window: domain.TimeWindow{Start: "08:00", End: "09:00"}, Duration: 0, Budget: domain.Money{AmountMinorUnits: 1000, Currency: "RUB"}}}
				return trip
			}(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "invalid trip budget - zero amount",
			trip: func() *domain.Trip {
				trip := newValidTrip()
				trip.Budget = domain.Money{AmountMinorUnits: 0, Currency: "RUB"}
				return trip
			}(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "invalid trip budget - negative amount",
			trip: func() *domain.Trip {
				trip := newValidTrip()
				trip.Budget = domain.Money{AmountMinorUnits: -100, Currency: "RUB"}
				return trip
			}(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "invalid trip budget - empty currency",
			trip: func() *domain.Trip {
				trip := newValidTrip()
				trip.Budget = domain.Money{AmountMinorUnits: 1000, Currency: ""}
				return trip
			}(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name:     "unsupported time zone",
			trip:     func() *domain.Trip { trip := newValidTrip(); trip.TimeZone = "Mars/Olympus"; return trip }(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "empty interests - valid",
			trip: func() *domain.Trip {
				trip := newValidTrip()
				trip.Interests = []domain.Interest{}
				return trip
			}(),
			wantErr:  nil,
			wantCode: codes.OK,
		},
		{
			name: "unsupported interest",
			trip: func() *domain.Trip {
				trip := newValidTrip()
				trip.Interests = []domain.Interest{domain.Interest("invalid_interest")}
				return trip
			}(),
			wantErr:  status.Error(codes.InvalidArgument, "invalid trip data"),
			wantCode: codes.InvalidArgument,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			repository := mocks.NewMockGenerateRouteRepository(ctrl)
			// Only the "valid trip" case reaches the repository: every invalid trip
			// fails validation before FindCandidates is called.
			if tt.wantErr == nil {
				repository.EXPECT().
					FindCandidates(gomock.Any(), gomock.Any()).
					Return(defaultCandidates(), nil)
			}

			service := generate_route_service.NewGenerateRouteService(repository)

			route, err := service.GenerateRoute(t.Context(), tt.trip)
			if tt.wantErr != nil {
				require.Error(t, err)
				require.Nil(t, route)
				require.Equal(t, tt.wantCode, status.Code(err))
			} else {
				require.NoError(t, err)
				require.NotNil(t, route)
			}
		})
	}
}

func TestGenerateRouteService_ValidTrip_ReturnsGeneratedRoute(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return(defaultCandidates(), nil)

	service := generate_route_service.NewGenerateRouteService(repository)

	route, err := service.GenerateRoute(t.Context(), newValidTrip())
	require.NoError(t, err)
	require.NotNil(t, route)

	assert.Equal(t, domain.RouteStatus(domain.RouteStatusGenerated), route.Status)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 2)
	require.Len(t, route.Days[0].Legs, 1)

	day := route.Days[0]
	assert.Equal(t, int64(1), day.ID)
	assert.Equal(t, 1, day.DayNumber)
	assert.NotZero(t, day.Date)
}

func TestGenerateRouteService_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)

	repositoryErr := errors.New("database is down")
	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return(nil, repositoryErr)

	service := generate_route_service.NewGenerateRouteService(repository)

	route, err := service.GenerateRoute(t.Context(), newValidTrip())

	require.Error(t, err)
	require.Nil(t, route)
	require.Equal(t, codes.Internal, status.Code(err))
	require.ErrorContains(t, err, "find candidate places")
	assert.ErrorContains(t, err, repositoryErr.Error())
}

func TestGenerateRouteService_OrganizeWorkingHoursError(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return([]generate_route_dto.PlaceRecord{
			{
				ID:                   1,
				Name:                 "Place without schedule",
				VisitDurationMinutes: 60,
				// No schedule and no exceptions: organizing working hours
				// cannot succeed for the trip dates.
			},
		}, nil)

	service := generate_route_service.NewGenerateRouteService(repository)

	route, err := service.GenerateRoute(t.Context(), newValidTrip())

	require.Error(t, err)
	require.Nil(t, route)
	require.Equal(t, codes.Internal, status.Code(err))
	assert.ErrorContains(t, err, "organize places working hours")
}

func TestGenerateRouteService_ItineraryError(t *testing.T) {
	ctrl := gomock.NewController(t)

	trip := newValidTrip()
	// The repository returns places successfully and their working hours can be
	// organized, but the itinerary cannot parse a year above 9999.
	trip.StartDate = time.Date(10000, time.May, 10, 0, 0, 0, 0, time.UTC)
	trip.EndDate = trip.StartDate

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return(defaultCandidates(), nil)

	service := generate_route_service.NewGenerateRouteService(repository)

	route, err := service.GenerateRoute(t.Context(), trip)

	require.Error(t, err)
	require.Nil(t, route)
	require.Equal(t, codes.Internal, status.Code(err))
	assert.ErrorContains(t, err, "generate itinerary")
}

func TestGenerateRouteService_PassesTripCriteriaToRepository(t *testing.T) {
	ctrl := gomock.NewController(t)

	var capturedCriteria generate_route_service.FindCandidatesCriteria
	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, criteria generate_route_service.FindCandidatesCriteria) ([]generate_route_dto.PlaceRecord, error) {
			capturedCriteria = criteria
			return defaultCandidates(), nil
		})

	service := generate_route_service.NewGenerateRouteService(repository)
	trip := newValidTrip()
	trip.Interests = []domain.Interest{domain.InterestFood, domain.InterestNature}

	_, err := service.GenerateRoute(t.Context(), trip)
	require.NoError(t, err)

	assert.Equal(t, trip.Interests, capturedCriteria.Interests)
	assert.True(t, trip.StartDate.Equal(capturedCriteria.Date))
}

func TestGenerateRouteService_UsesTheCityTheAppIsDesignedFor(t *testing.T) {
	ctrl := gomock.NewController(t)

	var capturedCriteria generate_route_service.FindCandidatesCriteria
	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, criteria generate_route_service.FindCandidatesCriteria) ([]generate_route_dto.PlaceRecord, error) {
			capturedCriteria = criteria
			return defaultCandidates(), nil
		})

	service := generate_route_service.NewGenerateRouteService(repository)

	_, err := service.GenerateRoute(t.Context(), newValidTrip())
	require.NoError(t, err)

	// The app currently supports a single city. This is expected to move into
	// the request once multi-city support is introduced.
	assert.Equal(t, "Nizhny Novgorod", capturedCriteria.CityName)
}

func TestGenerateRouteService_PassesContextToRepository(t *testing.T) {
	ctrl := gomock.NewController(t)

	type contextKey string

	capturedCtx := make(chan context.Context, 1)
	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, criteria generate_route_service.FindCandidatesCriteria) ([]generate_route_dto.PlaceRecord, error) {
			capturedCtx <- ctx
			return defaultCandidates(), nil
		})

	service := generate_route_service.NewGenerateRouteService(repository)
	ctx := context.WithValue(t.Context(), contextKey("request"), "value")

	_, err := service.GenerateRoute(ctx, newValidTrip())
	require.NoError(t, err)

	receivedCtx := <-capturedCtx

	require.Same(t, ctx, receivedCtx)
	require.Equal(t, "value", receivedCtx.Value(contextKey("request")))
}

func TestGenerateRouteService_GeneratedRouteUsesTripStartDate(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return(defaultCandidates(), nil)

	service := generate_route_service.NewGenerateRouteService(repository)
	trip := newValidTrip()
	trip.StartDate = time.Date(2031, time.June, 15, 9, 0, 0, 0, time.UTC)
	trip.EndDate = trip.StartDate

	route, err := service.GenerateRoute(t.Context(), trip)
	require.NoError(t, err)
	require.NotNil(t, route)

	// The first generated day must be placed on the trip's start date.
	require.Len(t, route.Days, 1)
	assert.Equal(t, trip.StartDate.Format(core_consts.Layout), route.Days[0].Date.Format(core_consts.Layout))
}

// Known defect: with zero candidate places the service returns a route whose
// only day has no stops, so the app persists an empty itinerary. Generation
// must fail instead.
func TestGenerateRouteService_NoCandidates_ReturnsError(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return([]generate_route_dto.PlaceRecord{}, nil)

	service := generate_route_service.NewGenerateRouteService(repository)

	route, err := service.GenerateRoute(t.Context(), newValidTrip())

	require.Error(t, err, "a trip without candidate places cannot produce a route")
	assert.Nil(t, route)
}

// Known defect: a single candidate still produces the hard-coded leg 1 -> 2,
// which references a stop that does not exist. Every leg must point at real
// stops.
func TestGenerateRouteService_SingleCandidate_HasNoDanglingLegs(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return([]generate_route_dto.PlaceRecord{
			{
				ID:                   1,
				CityName:             "Nizhny Novgorod",
				Name:                 "Only stop",
				Description:          "Only stop description",
				Latitude:             55.7539,
				Longitude:            37.6208,
				Address:              "Some stop address",
				VisitDurationMinutes: 60,
				Status:               "open",
				OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
				Schedule:             fullWeekSchedule(),
			},
		}, nil)

	service := generate_route_service.NewGenerateRouteService(repository)

	route, err := service.GenerateRoute(t.Context(), newValidTrip())
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 1)

	stopPositions := make(map[int]struct{}, len(route.Days[0].Stops))
	for _, stop := range route.Days[0].Stops {
		stopPositions[stop.Position] = struct{}{}
	}
	for _, leg := range route.Days[0].Legs {
		require.Contains(t, stopPositions, int(leg.FromStopID), "leg references a stop that does not exist")
		require.Contains(t, stopPositions, int(leg.ToStopID), "leg references a stop that does not exist")
	}
}

// Known defect: an unknown opening-hours status aborts generation with
// Internal. An unknown status means "we do not know the schedule", not "the
// data is invalid"; the place should be kept without working hours. The
// implementation only handles "unrestricted" and "known".
func TestGenerateRouteService_UnknownOpeningHoursStatus_DoesNotAbort(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return([]generate_route_dto.PlaceRecord{
			{
				ID:                   1,
				CityName:             "Nizhny Novgorod",
				Name:                 "Place with unknown hours",
				Description:          "Some place",
				Latitude:             55.7539,
				Longitude:            37.6208,
				Address:              "Some stop address",
				VisitDurationMinutes: 60,
				Status:               "open",
				OpeningHoursStatus:   domain.OpeningHoursStatusUnknown,
			},
		}, nil)

	service := generate_route_service.NewGenerateRouteService(repository)

	route, err := service.GenerateRoute(t.Context(), newValidTrip())

	require.NoError(t, err, "an unknown opening-hours status means unknown, not invalid")
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 1)
	assert.Equal(t, domain.OpeningHoursStatusUnknown, route.Days[0].Stops[0].OpeningHoursStatus)
	assert.Empty(t, route.Days[0].Stops[0].WorkingHours)
}

// BUG: unrestricted opening-hours status should be accepted.
func TestGenerateRouteService_UnrestrictedOpeningHoursStatus_DoesNotAbort(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return([]generate_route_dto.PlaceRecord{
			{
				ID:                   1,
				CityName:             "Nizhny Novgorod",
				Name:                 "Park",
				Description:          "Public park",
				Latitude:             55.7539,
				Longitude:            37.6208,
				Address:              "Park address",
				VisitDurationMinutes: 60,
				Status:               "open",
				OpeningHoursStatus:   domain.OpeningHoursStatusUnrestricted,
			},
		}, nil)

	service := generate_route_service.NewGenerateRouteService(repository)

	route, err := service.GenerateRoute(t.Context(), newValidTrip())

	require.NoError(t, err, "an unrestricted opening-hours status must not abort generation")
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 1)
	assert.Empty(t, route.Days[0].Stops[0].WorkingHours)
}

// BUG: invalid opening-hours status should be rejected.
func TestGenerateRouteService_InvalidOpeningHoursStatus_Aborts(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return([]generate_route_dto.PlaceRecord{
			{
				ID:                   1,
				CityName:             "Nizhny Novgorod",
				Name:                 "Place with invalid hours",
				Description:          "Some place",
				Latitude:             55.7539,
				Longitude:            37.6208,
				Address:              "Some stop address",
				VisitDurationMinutes: 60,
				Status:               "open",
				OpeningHoursStatus:   domain.OpeningHoursStatus("invalid"),
			},
		}, nil)

	service := generate_route_service.NewGenerateRouteService(repository)

	route, err := service.GenerateRoute(t.Context(), newValidTrip())

	require.Error(t, err)
	require.Nil(t, route)
	require.Equal(t, codes.Internal, status.Code(err))
	assert.ErrorContains(t, err, "unsupported opening hours status")
}

// BUG: multi-day trips are not supported - validation requires startDate == endDate.
func TestGenerateRouteService_MultiDayTrip_OnlyCreatesSingleDay(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return(defaultCandidates(), nil)

	service := generate_route_service.NewGenerateRouteService(repository)
	trip := newValidTrip()
	// Current validation requires startDate == endDate
	trip.StartDate = time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)
	trip.EndDate = time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC) // Same date

	route, err := service.GenerateRoute(t.Context(), trip)
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	assert.Equal(t, trip.StartDate.Format(core_consts.Layout), route.Days[0].Date.Format(core_consts.Layout))

	// BUG: Even if validation allowed multi-day, only 1 day is created
	// This test documents the single-day limitation
}

// BUG: context cancellation is not respected during generation.
func TestGenerateRouteService_ContextCancellation(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return(defaultCandidates(), nil)

	service := generate_route_service.NewGenerateRouteService(repository)

	// Create a context that's already canceled
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	route, err := service.GenerateRoute(ctx, newValidTrip())
	// Should respect context cancellation but currently doesn't
	require.NoError(t, err) // Documents the bug
	require.NotNil(t, route)
}

// BUG: route validation is commented out - invalid routes can be returned.
func TestGenerateRouteService_RouteValidationNotCalled(t *testing.T) {
	ctrl := gomock.NewController(t)

	// Return places with invalid data that should fail route validation
	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return([]generate_route_dto.PlaceRecord{
			{
				ID:                   1,
				CityName:             "Nizhny Novgorod",
				Name:                 "", // Invalid: empty name
				Description:          "",
				Latitude:             55.7539,
				Longitude:            37.6208,
				Address:              "",
				VisitDurationMinutes: -10, // Invalid: negative
				Status:               "open",
				OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
				Schedule:             fullWeekSchedule(),
			},
		}, nil)

	service := generate_route_service.NewGenerateRouteService(repository)

	route, err := service.GenerateRoute(t.Context(), newValidTrip())

	// The generated route is invalid (empty stop fields, negative visit
	// duration), so the service must not hand it to the caller.
	require.Error(t, err, "the service must validate the generated route before returning it")
	assert.Nil(t, route)
}

// BUG: daily schedule is not used for stop time generation.
func TestGenerateRouteService_DailyScheduleIgnored(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return(defaultCandidates(), nil)

	service := generate_route_service.NewGenerateRouteService(repository)
	trip := newValidTrip()
	trip.DailySchedule = domain.DailySchedule{StartTime: "09:00", EndTime: "18:00"}

	route, err := service.GenerateRoute(t.Context(), trip)
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 2)

	// Stop times don't respect daily schedule - they use time.Now()
	stop := route.Days[0].Stops[0]
	assert.NotEqual(t, trip.StartDate.Year(), stop.ArrivalTime.Year())
}

// BUG: meal requirements are not considered in route generation.
func TestGenerateRouteService_MealRequirementsIgnored(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return(defaultCandidates(), nil)

	service := generate_route_service.NewGenerateRouteService(repository)
	trip := newValidTrip()
	trip.MealRequirements = []domain.MealRequirement{
		{Type: domain.MealBreakfast, Window: domain.TimeWindow{Start: "08:00", End: "09:00"}, Duration: 30, Budget: domain.Money{AmountMinorUnits: 1000, Currency: "RUB"}},
		{Type: domain.MealLunch, Window: domain.TimeWindow{Start: "13:00", End: "14:00"}, Duration: 60, Budget: domain.Money{AmountMinorUnits: 2000, Currency: "RUB"}},
		{Type: domain.MealDinner, Window: domain.TimeWindow{Start: "19:00", End: "20:00"}, Duration: 60, Budget: domain.Money{AmountMinorUnits: 3000, Currency: "RUB"}},
	}

	route, err := service.GenerateRoute(t.Context(), trip)
	require.NoError(t, err)
	require.NotNil(t, route)
	// Meal requirements are completely ignored - no meal stops are added
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 2) // Only the original places
}

// BUG: budget is not considered in route generation.
func TestGenerateRouteService_BudgetIgnored(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return(defaultCandidates(), nil)

	service := generate_route_service.NewGenerateRouteService(repository)
	trip := newValidTrip()
	trip.Budget = domain.Money{AmountMinorUnits: 100, Currency: "RUB"} // Very small budget

	route, err := service.GenerateRoute(t.Context(), trip)
	require.NoError(t, err)
	require.NotNil(t, route)
	// Budget is completely ignored - route is generated regardless
}

// BUG: travel mode from trip is not used - always walking.
func TestGenerateRouteService_TravelModeHardcodedToWalking(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return(defaultCandidates(), nil)

	service := generate_route_service.NewGenerateRouteService(repository)
	trip := newValidTrip()

	route, err := service.GenerateRoute(t.Context(), trip)
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Legs, 1)

	leg := route.Days[0].Legs[0]
	assert.Equal(t, domain.TravelModeWalking, leg.TravelMode) // Always walking, not configurable
}

// BUG: coordinates are not used for distance/duration calculation.
func TestGenerateRouteService_CoordinatesNotUsedForRouting(t *testing.T) {
	ctrl := gomock.NewController(t)

	// Two places very far apart
	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return([]generate_route_dto.PlaceRecord{
			{
				ID:                   1,
				CityName:             "Nizhny Novgorod",
				Name:                 "Place A",
				Description:          "Place A",
				Latitude:             55.7539,
				Longitude:            37.6208,
				Address:              "Address A",
				VisitDurationMinutes: 60,
				Status:               "open",
				OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
				Schedule:             fullWeekSchedule(),
			},
			{
				ID:                   2,
				CityName:             "Nizhny Novgorod",
				Name:                 "Place B",
				Description:          "Place B",
				Latitude:             59.9343, // St. Petersburg - ~600km away
				Longitude:            30.3351,
				Address:              "Address B",
				VisitDurationMinutes: 60,
				Status:               "open",
				OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
				Schedule:             fullWeekSchedule(),
			},
		}, nil)

	service := generate_route_service.NewGenerateRouteService(repository)
	trip := newValidTrip()

	route, err := service.GenerateRoute(t.Context(), trip)
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Legs, 1)

	leg := route.Days[0].Legs[0]
	assert.Equal(t, 1000, leg.Distance) // Hardcoded 1000m, not actual ~600km
	// BUG: Duration is 2h (7200 seconds) not 60s - the code has 7200 * time.Second
	assert.Equal(t, 7200*time.Second, leg.Duration) // Hardcoded 2h, not actual travel time
}

// BUG: time zone is not used for time calculations
// Note: Only "Europe/Moscow" is supported by current validation.
func TestGenerateRouteService_TimeZoneIgnored(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return(defaultCandidates(), nil)

	service := generate_route_service.NewGenerateRouteService(repository)
	trip := newValidTrip()
	trip.TimeZone = "Europe/Moscow" // Only supported time zone

	route, err := service.GenerateRoute(t.Context(), trip)
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)

	// Times are based on time.Now() not the trip's time zone
	stop := route.Days[0].Stops[0]
	// The time zone is validated but not used for time calculations
	assert.Equal(t, time.Now().Location(), stop.ArrivalTime.Location())
}

// BUG: the planning area is not passed to the repository - hardcoded city.
func TestGenerateRouteService_PlanningAreaNotUsed(t *testing.T) {
	ctrl := gomock.NewController(t)

	var capturedCriteria generate_route_service.FindCandidatesCriteria
	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, criteria generate_route_service.FindCandidatesCriteria) ([]generate_route_dto.PlaceRecord, error) {
			capturedCriteria = criteria
			return defaultCandidates(), nil
		})

	service := generate_route_service.NewGenerateRouteService(repository)
	trip := newValidTrip()
	trip.PlanningArea = "St. Petersburg" // Different city

	_, err := service.GenerateRoute(t.Context(), trip)
	require.NoError(t, err)

	// Planning area is ignored - hardcoded to "Nizhny Novgorod"
	assert.Equal(t, "Nizhny Novgorod", capturedCriteria.CityName)
	assert.NotEqual(t, trip.PlanningArea, capturedCriteria.CityName)
}

// BUG: start coordinates are not used to find nearby places.
func TestGenerateRouteService_StartCoordinatesNotUsed(t *testing.T) {
	ctrl := gomock.NewController(t)

	var capturedCriteria generate_route_service.FindCandidatesCriteria
	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, criteria generate_route_service.FindCandidatesCriteria) ([]generate_route_dto.PlaceRecord, error) {
			capturedCriteria = criteria
			return defaultCandidates(), nil
		})

	service := generate_route_service.NewGenerateRouteService(repository)
	trip := newValidTrip()
	trip.StartCoordinates = domain.Coordinates{Latitude: 59.9343, Longitude: 30.3351} // St. Petersburg

	_, err := service.GenerateRoute(t.Context(), trip)
	require.NoError(t, err)

	// Start coordinates are not passed to repository
	// The criteria only has CityName, Interests, Date
	assert.Equal(t, "Nizhny Novgorod", capturedCriteria.CityName)
}

// BUG: place categories and interests are not used for filtering/matching.
func TestGenerateRouteService_PlaceCategoriesInterestsNotUsed(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return([]generate_route_dto.PlaceRecord{
			{
				ID:                   1,
				CityName:             "Nizhny Novgorod",
				Name:                 "Museum",
				Description:          "Art museum",
				PlaceType:            domain.PlaceType(domain.PlaceTypeInterior),
				Categories:           []domain.Category{domain.CategoryArtGallery},
				Interests:            []domain.Interest{domain.InterestArchitecture},
				Latitude:             55.7539,
				Longitude:            37.6208,
				Address:              "Museum address",
				VisitDurationMinutes: 60,
				Status:               "open",
				OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
				Schedule:             fullWeekSchedule(),
			},
		}, nil)

	service := generate_route_service.NewGenerateRouteService(repository)
	trip := newValidTrip()
	trip.Interests = []domain.Interest{domain.InterestFood} // No match with Architecture

	route, err := service.GenerateRoute(t.Context(), trip)
	require.NoError(t, err)
	require.NotNil(t, route)
	// Place is returned even though interests don't match
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 1)
}

// BUG: exceptions in opening hours are not handled correctly.
func TestGenerateRouteService_OpeningHoursExceptions(t *testing.T) {
	ctrl := gomock.NewController(t)

	exceptionDate := time.Date(2030, time.May, 10, 0, 0, 0, 0, time.UTC)
	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return([]generate_route_dto.PlaceRecord{
			{
				ID:                   1,
				CityName:             "Nizhny Novgorod",
				Name:                 "Museum",
				Description:          "Museum with exception",
				Latitude:             55.7539,
				Longitude:            37.6208,
				Address:              "Museum address",
				VisitDurationMinutes: 60,
				Status:               "open",
				OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
				Schedule:             fullWeekSchedule(),
				Exceptions: []generate_route_dto.Exception{
					{ExceptionDate: exceptionDate, IsClosed: true},
				},
			},
		}, nil)

	service := generate_route_service.NewGenerateRouteService(repository)
	trip := newValidTrip()
	trip.StartDate = exceptionDate
	trip.EndDate = exceptionDate

	route, err := service.GenerateRoute(t.Context(), trip)
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 1)

	stop := route.Days[0].Stops[0]
	// The exception should be reflected in working hours
	assert.Len(t, stop.WorkingHours, 1)
	assert.True(t, stop.WorkingHours[0].IsClosed)
}

// BUG: multiple places with same ID cause duplicate stops - position is correctly assigned based on index.
func TestGenerateRouteService_DuplicatePlaceIDs(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return([]generate_route_dto.PlaceRecord{
			{
				ID:                   1,
				CityName:             "Nizhny Novgorod",
				Name:                 "Place A",
				Description:          "First",
				Latitude:             55.7539,
				Longitude:            37.6208,
				Address:              "Address A",
				VisitDurationMinutes: 60,
				Status:               "open",
				OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
				Schedule:             fullWeekSchedule(),
			},
			{
				ID:                   1, // Same ID
				CityName:             "Nizhny Novgorod",
				Name:                 "Place B",
				Description:          "Second",
				Latitude:             55.7539,
				Longitude:            37.6208,
				Address:              "Address B",
				VisitDurationMinutes: 60,
				Status:               "open",
				OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
				Schedule:             fullWeekSchedule(),
			},
		}, nil)

	service := generate_route_service.NewGenerateRouteService(repository)

	route, err := service.GenerateRoute(t.Context(), newValidTrip())
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 2)

	// Positions are assigned based on index (1 and 2), not PlaceID
	// This is actually correct behavior - Position is index-based
	assert.Equal(t, 1, route.Days[0].Stops[0].Position)
	assert.Equal(t, 2, route.Days[0].Stops[1].Position)

	// But PlaceID is duplicated - this could cause issues elsewhere
	assert.Equal(t, int64(1), route.Days[0].Stops[0].PlaceID)
	assert.Equal(t, int64(1), route.Days[0].Stops[1].PlaceID)
}

// BUG: place status "closed" places are included in route.
func TestGenerateRouteService_ClosedPlacesIncluded(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return([]generate_route_dto.PlaceRecord{
			{
				ID:                   1,
				CityName:             "Nizhny Novgorod",
				Name:                 "Closed Museum",
				Description:          "Permanently closed",
				Latitude:             55.7539,
				Longitude:            37.6208,
				Address:              "Museum address",
				VisitDurationMinutes: 60,
				Status:               "closed", // Not "open"
				OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
				Schedule:             fullWeekSchedule(),
			},
		}, nil)

	service := generate_route_service.NewGenerateRouteService(repository)

	route, err := service.GenerateRoute(t.Context(), newValidTrip())
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 1)

	// Closed place is included in route - should be filtered out
	stop := route.Days[0].Stops[0]
	assert.Equal(t, "Closed Museum", stop.Name)
}

// BUG: no validation of route before returning.
func TestGenerateRouteService_RouteNotValidated(t *testing.T) {
	ctrl := gomock.NewController(t)

	// Places that will create invalid route (empty stops)
	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return([]generate_route_dto.PlaceRecord{
			{
				ID:                   1,
				CityName:             "Nizhny Novgorod",
				Name:                 "",
				Description:          "",
				Latitude:             55.7539,
				Longitude:            37.6208,
				Address:              "",
				VisitDurationMinutes: -10,
				Status:               "open",
				OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
				Schedule:             fullWeekSchedule(),
			},
		}, nil)

	service := generate_route_service.NewGenerateRouteService(repository)

	route, err := service.GenerateRoute(t.Context(), newValidTrip())
	require.NoError(t, err)
	require.NotNil(t, route)

	// Route validation is commented out in generateRoute.go
	err = route.Validate()
	require.Error(t, err) // This documents the bug
}

// BUG: empty place description is not handled.
func TestGenerateRouteService_EmptyPlaceDescription(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return([]generate_route_dto.PlaceRecord{
			{
				ID:                   1,
				CityName:             "Nizhny Novgorod",
				Name:                 "Place",
				Description:          "",
				Latitude:             55.7539,
				Longitude:            37.6208,
				Address:              "Address",
				VisitDurationMinutes: 60,
				Status:               "open",
				OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
				Schedule:             fullWeekSchedule(),
			},
		}, nil)

	service := generate_route_service.NewGenerateRouteService(repository)

	route, err := service.GenerateRoute(t.Context(), newValidTrip())
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 1)

	stop := route.Days[0].Stops[0]
	assert.Empty(t, stop.Description) // Empty description accepted
}

// BUG: place type not validated.
func TestGenerateRouteService_InvalidPlaceType(t *testing.T) {
	ctrl := gomock.NewController(t)

	repository := mocks.NewMockGenerateRouteRepository(ctrl)
	repository.EXPECT().
		FindCandidates(gomock.Any(), gomock.Any()).
		Return([]generate_route_dto.PlaceRecord{
			{
				ID:                   1,
				CityName:             "Nizhny Novgorod",
				Name:                 "Place",
				Description:          "Place",
				PlaceType:            domain.PlaceType("invalid_type"),
				Latitude:             55.7539,
				Longitude:            37.6208,
				Address:              "Address",
				VisitDurationMinutes: 60,
				Status:               "open",
				OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
				Schedule:             fullWeekSchedule(),
			},
		}, nil)

	service := generate_route_service.NewGenerateRouteService(repository)

	route, err := service.GenerateRoute(t.Context(), newValidTrip())
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 1)

	stop := route.Days[0].Stops[0]
	// PlaceType is stored in the domain.Place but not validated
	// The Categories field is separate from PlaceType
	assert.Equal(t, []domain.Category(nil), stop.Categories)
	// The PlaceType is not directly accessible on RouteStop - it's only in domain.Place
	// This test documents that invalid PlaceType is accepted without validation
}

// The service returns plain Go errors; the MapErrors interceptor maps them to
// gRPC status codes at the transport boundary.
func TestGenerateRouteService_MapsErrorCategoriesToGRPCCodes(t *testing.T) {
	runThroughMapErrors := func(t *testing.T, service *generate_route_service.GenerateRouteService, trip *domain.Trip) error {
		t.Helper()

		interceptor := core_interceptor.MapErrors()
		_, err := interceptor(t.Context(), trip, &grpc.UnaryServerInfo{}, func(ctx context.Context, req any) (any, error) {
			return service.GenerateRoute(ctx, req.(*domain.Trip))
		})

		return err
	}

	t.Run("invalid trip is InvalidArgument", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repository := mocks.NewMockGenerateRouteRepository(ctrl)
		service := generate_route_service.NewGenerateRouteService(repository)

		trip := newValidTrip()
		trip.Name = ""

		err := runThroughMapErrors(t, service, trip)

		require.Error(t, err)
		require.Equal(t, codes.InvalidArgument, status.Code(err),
			"a rejected trip must be InvalidArgument, got %s: %v", status.Code(err), err)
	})

	t.Run("repository failure is Internal", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repository := mocks.NewMockGenerateRouteRepository(ctrl)
		repository.EXPECT().
			FindCandidates(gomock.Any(), gomock.Any()).
			Return(nil, core_errors.NewError(errors.New("database is down"), core_errors.CategoryDatabase))
		service := generate_route_service.NewGenerateRouteService(repository)

		err := runThroughMapErrors(t, service, newValidTrip())

		require.Error(t, err)
		require.Equal(t, codes.Internal, status.Code(err),
			"a database failure must be Internal, got %s: %v", status.Code(err), err)
	})
}
