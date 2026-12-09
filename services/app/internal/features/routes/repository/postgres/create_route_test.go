package routes_postgres_repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_postgres_pool "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/mocks"
)

var (
	errScanError      = fmt.Errorf("scan error")
	errRouteDayError  = fmt.Errorf("route day error")
	errRouteStopError = fmt.Errorf("route stop error")
	errRouteLegError  = fmt.Errorf("route leg error")
	errBeginError     = fmt.Errorf("begin error")
	errCommitError    = fmt.Errorf("commit failed")
)

func TestRoutesRepository_CreateRoute_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	routesRepository := NewRoutesRepository(mockPool)

	tripID := int64(1)
	tripVersion := int64(1)
	status := domain.RouteStatus(domain.RouteStatusGenerated)

	expectedRoute := &domain.Route{
		ID:          1,
		TripID:      1,
		TripVersion: 1,
		Version:     1,
		Status:      status,
		Days:        nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockRow.EXPECT().
		Scan(anyArgs(7)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = expectedRoute.ID
			*destinations[1].(*int64) = expectedRoute.TripID
			*destinations[2].(*int64) = expectedRoute.TripVersion
			*destinations[3].(*int64) = expectedRoute.Version
			*destinations[4].(*domain.RouteStatus) = expectedRoute.Status
			*destinations[5].(*time.Time) = expectedRoute.CreatedAt
			*destinations[6].(*time.Time) = expectedRoute.UpdatedAt
			return nil
		})

	mockPool.EXPECT().
		OpTimeout().
		Return(5 * time.Second)

	mockPool.EXPECT().
		Begin(
			gomock.Any(),
		).
		Return(mockTx, nil)

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			createRouteQuery,
			tripID,
			tripVersion,
			status,
		).
		Return(mockRow)

	mockTx.EXPECT().
		Commit(
			gomock.Any(),
		).
		Return(nil)

	createdRoute, err := routesRepository.CreateRoute(
		context.Background(),
		1,
		&domain.Trip{ID: tripID, Version: tripVersion},
		&domain.RouteCreate{Status: status},
	)
	require.NoError(t, err)
	assert.Equal(t, expectedRoute, createdRoute)
}

func TestRoutesRepository_CreateRoute_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	routesRepository := NewRoutesRepository(mockPool)

	tripID := int64(1)
	tripVersion := int64(1)
	status := domain.RouteStatus(domain.RouteStatusGenerated)
	scanError := errScanError

	mockRow.EXPECT().
		Scan(anyArgs(7)...).
		Return(scanError)

	mockPool.EXPECT().
		OpTimeout().
		Return(5 * time.Second)

	mockPool.EXPECT().
		Begin(
			gomock.Any(),
		).
		Return(mockTx, nil)

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			createRouteQuery,
			tripID,
			tripVersion,
			status,
		).
		Return(mockRow)

	mockTx.EXPECT().
		Rollback(
			gomock.Any(),
		).
		Return(nil)

	// Defer Commit still runs after Rollback
	mockTx.EXPECT().
		Commit(
			gomock.Any(),
		).
		Return(nil)

	createdRoute, err := routesRepository.CreateRoute(
		context.Background(),
		1,
		&domain.Trip{ID: tripID, Version: tripVersion},
		&domain.RouteCreate{Status: status},
	)
	require.ErrorIs(t, err, scanError)
	assert.Nil(t, createdRoute)
}

func TestRoutesRepository_CreateRoute_RouteDayError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	mockRouteDayRow := mocks.NewMockRow(ctrl)
	routesRepository := NewRoutesRepository(mockPool)

	tripID := int64(1)
	tripVersion := int64(1)
	status := domain.RouteStatus(domain.RouteStatusGenerated)
	routeDayError := errRouteDayError

	// First, the route is created successfully
	mockRow.EXPECT().
		Scan(anyArgs(7)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1
			*destinations[1].(*int64) = tripID
			*destinations[2].(*int64) = tripVersion
			*destinations[3].(*int64) = 1
			*destinations[4].(*domain.RouteStatus) = status
			*destinations[5].(*time.Time) = time.Now()
			*destinations[6].(*time.Time) = time.Now()
			return nil
		})

	mockPool.EXPECT().
		OpTimeout().
		Return(5 * time.Second)

	mockPool.EXPECT().
		Begin(
			gomock.Any(),
		).
		Return(mockTx, nil)

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			createRouteQuery,
			tripID,
			tripVersion,
			status,
		).
		Return(mockRow)

	// Then, when creating route day, it fails
	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			createRouteDayQuery,
			gomock.Any(), // routeResponse.ID
			gomock.Any(), // day.Date
			gomock.Any(), // day.DayNumber
		).
		Return(mockRouteDayRow)

	mockRouteDayRow.EXPECT().
		Scan(anyArgs(3)...).
		Return(routeDayError)

	mockTx.EXPECT().
		Rollback(
			gomock.Any(),
		).
		Return(nil)

	mockTx.EXPECT().
		Commit(
			gomock.Any(),
		).
		Return(nil)

	createdRoute, err := routesRepository.CreateRoute(
		context.Background(),
		1,
		&domain.Trip{ID: tripID, Version: tripVersion},
		&domain.RouteCreate{
			Status: status,
			Days: []domain.RouteDay{
				{
					Date:      time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC),
					DayNumber: 1,
					Stops:     []domain.RouteStop{},
					Legs:      []domain.RouteLeg{},
				},
			},
		},
	)
	require.ErrorIs(t, err, routeDayError)
	assert.Nil(t, createdRoute)
}

func TestRoutesRepository_CreateRoute_RouteStopError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	mockRouteDayRow := mocks.NewMockRow(ctrl)
	mockRouteStopRow := mocks.NewMockRow(ctrl)
	routesRepository := NewRoutesRepository(mockPool)

	tripID := int64(1)
	tripVersion := int64(1)
	status := domain.RouteStatus(domain.RouteStatusGenerated)
	routeStopError := errRouteStopError

	// First, the route is created successfully
	mockRow.EXPECT().
		Scan(anyArgs(7)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1
			*destinations[1].(*int64) = tripID
			*destinations[2].(*int64) = tripVersion
			*destinations[3].(*int64) = 1
			*destinations[4].(*domain.RouteStatus) = status
			*destinations[5].(*time.Time) = time.Now()
			*destinations[6].(*time.Time) = time.Now()
			return nil
		})

	// Then, the route day is created successfully
	mockRouteDayRow.EXPECT().
		Scan(anyArgs(3)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1 // route day ID
			*destinations[1].(*time.Time) = time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC)
			*destinations[2].(*int64) = 1 // day number
			return nil
		})

	mockPool.EXPECT().
		OpTimeout().
		Return(5 * time.Second)

	mockPool.EXPECT().
		Begin(
			gomock.Any(),
		).
		Return(mockTx, nil)

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			createRouteQuery,
			tripID,
			tripVersion,
			status,
		).
		Return(mockRow)

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			createRouteDayQuery,
			gomock.Any(), // routeResponse.ID
			gomock.Any(), // day.Date
			gomock.Any(), // day.DayNumber
		).
		Return(mockRouteDayRow)

	// Then, when creating route stop, it fails
	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			createRouteStopQuery,
			gomock.Any(), // routeDayID
			gomock.Any(), // stop.PlaceID
			gomock.Any(), // stop.Position
			gomock.Any(), // stop.Name
			gomock.Any(), // stop.Description
			gomock.Any(), // stop.Categories
			gomock.Any(), // stop.Interests
			gomock.Any(), // stop.Address
			gomock.Any(), // stop.WebsiteURL
			gomock.Any(), // stop.Phone
			gomock.Any(), // stop.VisitDurationMinutes
			gomock.Any(), // stop.OpeningHoursStatus
			gomock.Any(), // stop.Coordinates.Latitude
			gomock.Any(), // stop.Coordinates.Longitude
			gomock.Any(), // stop.ArrivalTime
			gomock.Any(), // stop.DepartureTime
		).
		Return(mockRouteStopRow)

	mockRouteStopRow.EXPECT().
		Scan(anyArgs(16)...).
		Return(routeStopError)

	mockTx.EXPECT().
		Rollback(
			gomock.Any(),
		).
		Return(nil)

	mockTx.EXPECT().
		Commit(
			gomock.Any(),
		).
		Return(nil)

	createdRoute, err := routesRepository.CreateRoute(
		context.Background(),
		1,
		&domain.Trip{ID: tripID, Version: tripVersion},
		&domain.RouteCreate{
			Status: status,
			Days: []domain.RouteDay{
				{
					Date:      time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC),
					DayNumber: 1,
					Stops: []domain.RouteStop{
						{
							PlaceID:       1,
							Position:      1,
							Name:          "Test Stop",
							Description:   "Test Description",
							Coordinates:   domain.Coordinates{Latitude: 55.7539, Longitude: 37.6208},
							ArrivalTime:   time.Date(2026, time.November, 14, 9, 0, 0, 0, time.UTC),
							DepartureTime: time.Date(2026, time.November, 14, 10, 0, 0, 0, time.UTC),
						},
					},
					Legs: []domain.RouteLeg{},
				},
			},
		},
	)
	require.ErrorIs(t, err, routeStopError)
	assert.Nil(t, createdRoute)
}

func TestRoutesRepository_CreateRoute_RouteLegError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	mockRouteDayRow := mocks.NewMockRow(ctrl)
	mockRouteStopRow := mocks.NewMockRow(ctrl)
	mockRouteLegRow := mocks.NewMockRow(ctrl)
	routesRepository := NewRoutesRepository(mockPool)

	tripID := int64(1)
	tripVersion := int64(1)
	status := domain.RouteStatus(domain.RouteStatusGenerated)
	routeLegError := errRouteLegError

	// First, the route is created successfully
	mockRow.EXPECT().
		Scan(anyArgs(7)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1
			*destinations[1].(*int64) = tripID
			*destinations[2].(*int64) = tripVersion
			*destinations[3].(*int64) = 1
			*destinations[4].(*domain.RouteStatus) = status
			*destinations[5].(*time.Time) = time.Now()
			*destinations[6].(*time.Time) = time.Now()
			return nil
		})

	// Then, the route day is created successfully
	mockRouteDayRow.EXPECT().
		Scan(anyArgs(3)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1 // route day ID
			*destinations[1].(*time.Time) = time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC)
			*destinations[2].(*int64) = 1 // day number
			return nil
		})

	// Then, the route stop is created successfully
	mockRouteStopRow.EXPECT().
		Scan(anyArgs(16)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1 // stop ID
			*destinations[1].(*int64) = 1 // place ID
			*destinations[2].(*int64) = 1 // position
			*destinations[3].(*string) = "Test Stop"
			*destinations[4].(*string) = "Test Description"
			*destinations[5].(*[]domain.Category) = []domain.Category{}
			*destinations[6].(*[]domain.Interest) = []domain.Interest{}
			*destinations[7].(*string) = "Test Address"
			*destinations[8].(**string) = nil
			*destinations[9].(**string) = nil
			*destinations[10].(*int) = 60 // visit duration in minutes
			*destinations[11].(*domain.OpeningHoursStatus) = domain.OpeningHoursStatusKnown
			*destinations[12].(*float64) = 55.7539 // latitude
			*destinations[13].(*float64) = 37.6208 // longitude
			*destinations[14].(*time.Time) = time.Date(2026, time.November, 14, 9, 0, 0, 0, time.UTC)
			*destinations[15].(*time.Time) = time.Date(2026, time.November, 14, 10, 0, 0, 0, time.UTC)
			return nil
		})

	// Then, when creating route leg, it fails
	mockRouteLegRow.EXPECT().
		Scan(anyArgs(6)...).
		Return(routeLegError)

	mockPool.EXPECT().
		OpTimeout().
		Return(5 * time.Second)

	mockPool.EXPECT().
		Begin(
			gomock.Any(),
		).
		Return(mockTx, nil)

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			createRouteQuery,
			tripID,
			tripVersion,
			status,
		).
		Return(mockRow)

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			createRouteDayQuery,
			gomock.Any(), // routeResponse.ID
			gomock.Any(), // day.Date
			gomock.Any(), // day.DayNumber
		).
		Return(mockRouteDayRow)

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			createRouteStopQuery,
			gomock.Any(), // routeDayID
			gomock.Any(), // stop.PlaceID
			gomock.Any(), // stop.Position
			gomock.Any(), // stop.Name
			gomock.Any(), // stop.Description
			gomock.Any(), // stop.Categories
			gomock.Any(), // stop.Interests
			gomock.Any(), // stop.Address
			gomock.Any(), // stop.WebsiteURL
			gomock.Any(), // stop.Phone
			gomock.Any(), // stop.VisitDurationMinutes
			gomock.Any(), // stop.OpeningHoursStatus
			gomock.Any(), // stop.Coordinates.Latitude
			gomock.Any(), // stop.Coordinates.Longitude
			gomock.Any(), // stop.ArrivalTime
			gomock.Any(), // stop.DepartureTime
		).
		Return(mockRouteStopRow)

	mockRouteStopRow2 := mocks.NewMockRow(ctrl)
	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			createRouteStopQuery,
			gomock.Any(), // routeDayID
			gomock.Any(), // stop.PlaceID
			gomock.Any(), // stop.Position
			gomock.Any(), // stop.Name
			gomock.Any(), // stop.Description
			gomock.Any(), // stop.Categories
			gomock.Any(), // stop.Interests
			gomock.Any(), // stop.Address
			gomock.Any(), // stop.WebsiteURL
			gomock.Any(), // stop.Phone
			gomock.Any(), // stop.VisitDurationMinutes
			gomock.Any(), // stop.OpeningHoursStatus
			gomock.Any(), // stop.Coordinates.Latitude
			gomock.Any(), // stop.Coordinates.Longitude
			gomock.Any(), // stop.ArrivalTime
			gomock.Any(), // stop.DepartureTime
		).
		Return(mockRouteStopRow2)
	mockRouteStopRow2.EXPECT().
		Scan(anyArgs(16)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 2 // stop ID
			*destinations[1].(*int64) = 2 // place ID
			*destinations[2].(*int64) = 2 // position
			*destinations[3].(*string) = "Test Stop 2"
			*destinations[4].(*string) = "Test Description 2"
			*destinations[5].(*[]domain.Category) = []domain.Category{}
			*destinations[6].(*[]domain.Interest) = []domain.Interest{}
			*destinations[7].(*string) = "Test Address"
			*destinations[8].(**string) = nil
			*destinations[9].(**string) = nil
			*destinations[10].(*int) = 60 // visit duration in minutes
			*destinations[11].(*domain.OpeningHoursStatus) = domain.OpeningHoursStatusKnown
			*destinations[12].(*float64) = 55.8539 // latitude
			*destinations[13].(*float64) = 37.7208 // longitude
			*destinations[14].(*time.Time) = time.Date(2026, time.November, 14, 11, 0, 0, 0, time.UTC)
			*destinations[15].(*time.Time) = time.Date(2026, time.November, 14, 12, 0, 0, 0, time.UTC)
			return nil
		})

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			createRouteLegQuery,
			gomock.Any(), // routeDayID
			gomock.Any(), // mapStopIDInTripToStopIDInDB[leg.FromStopID]
			gomock.Any(), // mapStopIDInTripToStopIDInDB[leg.ToStopID]
			gomock.Any(), // leg.TravelMode
			gomock.Any(), // leg.Distance
			gomock.Any(), // durationToSeconds(leg.Duration)
		).
		Return(mockRouteLegRow)

	mockTx.EXPECT().
		Rollback(
			gomock.Any(),
		).
		Return(nil)

	mockTx.EXPECT().
		Commit(
			gomock.Any(),
		).
		Return(nil)

	createdRoute, err := routesRepository.CreateRoute(
		context.Background(),
		1,
		&domain.Trip{ID: tripID, Version: tripVersion},
		&domain.RouteCreate{
			Status: status,
			Days: []domain.RouteDay{
				{
					Date:      time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC),
					DayNumber: 1,
					Stops: []domain.RouteStop{
						{
							PlaceID:       1,
							Position:      1,
							Name:          "Test Stop",
							Description:   "Test Description",
							Coordinates:   domain.Coordinates{Latitude: 55.7539, Longitude: 37.6208},
							ArrivalTime:   time.Date(2026, time.November, 14, 9, 0, 0, 0, time.UTC),
							DepartureTime: time.Date(2026, time.November, 14, 10, 0, 0, 0, time.UTC),
						},
						{
							PlaceID:       2,
							Position:      2,
							Name:          "Test Stop 2",
							Description:   "Test Description 2",
							Coordinates:   domain.Coordinates{Latitude: 55.8539, Longitude: 37.7208},
							ArrivalTime:   time.Date(2026, time.November, 14, 11, 0, 0, 0, time.UTC),
							DepartureTime: time.Date(2026, time.November, 14, 12, 0, 0, 0, time.UTC),
						},
					},
					Legs: []domain.RouteLeg{
						{
							FromStopID: 1,
							ToStopID:   2,
							TravelMode: domain.TravelModeWalking,
							Distance:   1000,
							Duration:   time.Minute,
						},
					},
				},
			},
		},
	)
	require.ErrorIs(t, err, routeLegError)
	assert.Nil(t, createdRoute)
}

func TestRoutesRepository_CreateRoute_WithMultipleDaysAndStops(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	mockRouteDayRows := make([]*mocks.MockRow, 2)
	mockRouteStopRows := make([]*mocks.MockRow, 4)
	mockRouteLegRows := make([]*mocks.MockRow, 2)
	for i := range mockRouteDayRows {
		mockRouteDayRows[i] = mocks.NewMockRow(ctrl)
	}
	for i := range mockRouteStopRows {
		mockRouteStopRows[i] = mocks.NewMockRow(ctrl)
	}
	for i := range mockRouteLegRows {
		mockRouteLegRows[i] = mocks.NewMockRow(ctrl)
	}
	routesRepository := NewRoutesRepository(mockPool)

	tripID := int64(1)
	tripVersion := int64(1)
	status := domain.RouteStatus(domain.RouteStatusGenerated)

	// First, the route is created successfully
	mockRow.EXPECT().
		Scan(anyArgs(7)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1
			*destinations[1].(*int64) = tripID
			*destinations[2].(*int64) = tripVersion
			*destinations[3].(*int64) = 1
			*destinations[4].(*domain.RouteStatus) = status
			*destinations[5].(*time.Time) = time.Now()
			*destinations[6].(*time.Time) = time.Now()
			return nil
		})

	mockPool.EXPECT().
		OpTimeout().
		Return(5 * time.Second)

	mockPool.EXPECT().
		Begin(
			gomock.Any(),
		).
		Return(mockTx, nil)

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			createRouteQuery,
			tripID,
			tripVersion,
			status,
		).
		Return(mockRow)

	for dayInd := range 2 {
		mockTx.EXPECT().
			QueryRow(
				gomock.Any(),
				createRouteDayQuery,
				gomock.Any(), // routeResponse.ID
				gomock.Any(), // day.Date
				gomock.Any(), // day.DayNumber
			).
			Return(mockRouteDayRows[dayInd])
		mockRouteDayRows[dayInd].EXPECT().
			Scan(anyArgs(3)...).
			DoAndReturn(func(destinations ...any) error {
				*destinations[0].(*int64) = int64(dayInd + 1) // route day ID
				*destinations[1].(*time.Time) = time.Date(2026, time.November, 14+dayInd, 0, 0, 0, 0, time.UTC)
				*destinations[2].(*int) = dayInd + 1 // day number
				return nil
			})

		for stopInd := range 2 {
			mockTx.EXPECT().
				QueryRow(
					gomock.Any(),
					createRouteStopQuery,
					gomock.Any(), // routeDayID
					gomock.Any(), // stop.PlaceID
					gomock.Any(), // stop.Position
					gomock.Any(), // stop.Name
					gomock.Any(), // stop.Description
					gomock.Any(), // stop.Categories
					gomock.Any(), // stop.Interests
					gomock.Any(), // stop.Address
					gomock.Any(), // stop.WebsiteURL
					gomock.Any(), // stop.Phone
					gomock.Any(), // stop.VisitDurationMinutes
					gomock.Any(), // stop.OpeningHoursStatus
					gomock.Any(), // stop.Coordinates.Latitude
					gomock.Any(), // stop.Coordinates.Longitude
					gomock.Any(), // stop.ArrivalTime
					gomock.Any(), // stop.DepartureTime
				).
				Return(mockRouteStopRows[dayInd*2+stopInd])
			mockRouteStopRows[dayInd*2+stopInd].EXPECT().
				Scan(anyArgs(16)...).
				DoAndReturn(func(destinations ...any) error {
					stopID := dayInd*2 + stopInd
					*destinations[0].(*int64) = int64(stopID + 1) // stop ID
					*destinations[1].(*int64) = int64(stopID + 1) // place ID
					*destinations[2].(*int) = stopInd + 1         // position within the day
					*destinations[3].(*string) = fmt.Sprintf("Test Stop %d", stopID+1)
					*destinations[4].(*string) = fmt.Sprintf("Test Description %d", stopID+1)
					*destinations[5].(*[]domain.Category) = []domain.Category{}
					*destinations[6].(*[]domain.Interest) = []domain.Interest{}
					*destinations[7].(*string) = fmt.Sprintf("Test Address %d", stopID+1)
					*destinations[8].(**string) = nil
					*destinations[9].(**string) = nil
					*destinations[10].(*int) = 60 // visit duration in minutes
					*destinations[11].(*domain.OpeningHoursStatus) = domain.OpeningHoursStatusKnown
					*destinations[12].(*float64) = 55.7539 + float64(stopInd)*0.1 // latitude
					*destinations[13].(*float64) = 37.6208 + float64(stopInd)*0.1 // longitude
					*destinations[14].(*time.Time) = time.Date(2026, time.November, 14+dayInd, 9, 0, 0, 0, time.UTC)
					*destinations[15].(*time.Time) = time.Date(2026, time.November, 14+dayInd, 10, 0, 0, 0, time.UTC)
					return nil
				})

			mockOpeningHoursRow := mocks.NewMockRow(ctrl)
			mockOpeningHoursRow.EXPECT().
				Scan(anyArgs(3)...).
				DoAndReturn(func(destinations ...any) error {
					*destinations[0].(**int) = new(9)
					*destinations[1].(**int) = new(18)
					return nil
				})
			mockTx.EXPECT().
				QueryRow(
					gomock.Any(),
					createOpeningHoursQuery,
					gomock.Any(), // stop ID
					gomock.Any(), // opens at
					gomock.Any(), // closes at
					gomock.Any(), // is_closed
				).
				Return(mockOpeningHoursRow)
		}
		mockTx.EXPECT().
			QueryRow(
				gomock.Any(),
				createRouteLegQuery,
				gomock.Any(), // routeDayID
				gomock.Any(), // mapStopIDInTripToStopIDInDB[leg.FromStopID]
				gomock.Any(), // mapStopIDInTripToStopIDInDB[leg.ToStopID]
				gomock.Any(), // leg.TravelMode
				gomock.Any(), // leg.Distance
				gomock.Any(), // durationToSeconds(leg.Duration)
			).
			Return(mockRouteLegRows[dayInd])
		mockRouteLegRows[dayInd].EXPECT().
			Scan(anyArgs(6)...).
			DoAndReturn(func(destinations ...any) error {
				*destinations[0].(*int64) = int64(dayInd + 1) // leg ID
				*destinations[1].(*int64) = 1                 // from stop ID
				*destinations[2].(*int64) = 2                 // to stop ID
				*destinations[3].(*domain.TravelMode) = domain.TravelModeWalking
				*destinations[4].(*int) = 1000 + dayInd*500       // distance
				*destinations[5].(*int64) = int64(60 + dayInd*30) // duration in seconds
				return nil
			})
	}

	mockTx.EXPECT().
		Commit(
			gomock.Any(),
		).
		Return(nil)

	createdRoute, err := routesRepository.CreateRoute(
		context.Background(),
		1,
		&domain.Trip{ID: tripID, Version: tripVersion},
		&domain.RouteCreate{
			Status: status,
			Days: []domain.RouteDay{
				{
					Date:      time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC),
					DayNumber: 1,
					Stops: []domain.RouteStop{
						{
							PlaceID:       1,
							Position:      1,
							Name:          "Test Stop 1",
							Description:   "Test Description 1",
							WorkingHours:  []domain.WorkingHours{{OpensAt: new(9), ClosesAt: new(18)}},
							Coordinates:   domain.Coordinates{Latitude: 55.7539, Longitude: 37.6208},
							ArrivalTime:   time.Date(2026, time.November, 14, 9, 0, 0, 0, time.UTC),
							DepartureTime: time.Date(2026, time.November, 14, 10, 0, 0, 0, time.UTC),
						},
						{
							PlaceID:       2,
							Position:      2,
							Name:          "Test Stop 2",
							Description:   "Test Description 2",
							WorkingHours:  []domain.WorkingHours{{OpensAt: new(10), ClosesAt: new(20)}},
							Coordinates:   domain.Coordinates{Latitude: 55.8539, Longitude: 37.7208},
							ArrivalTime:   time.Date(2026, time.November, 14, 11, 0, 0, 0, time.UTC),
							DepartureTime: time.Date(2026, time.November, 14, 12, 0, 0, 0, time.UTC),
						},
					},
					Legs: []domain.RouteLeg{
						{
							FromStopID: 1,
							ToStopID:   2,
							TravelMode: domain.TravelModeWalking,
							Distance:   1000,
							Duration:   time.Minute,
						},
					},
				},
				{
					Date:      time.Date(2026, time.November, 15, 0, 0, 0, 0, time.UTC),
					DayNumber: 2,
					Stops: []domain.RouteStop{
						{
							PlaceID:       3,
							Position:      1,
							Name:          "Test Stop 3",
							Description:   "Test Description 3",
							WorkingHours:  []domain.WorkingHours{{OpensAt: new(9), ClosesAt: new(19)}},
							Coordinates:   domain.Coordinates{Latitude: 55.9539, Longitude: 37.8208},
							ArrivalTime:   time.Date(2026, time.November, 15, 9, 0, 0, 0, time.UTC),
							DepartureTime: time.Date(2026, time.November, 15, 10, 0, 0, 0, time.UTC),
						},
						{
							PlaceID:       4,
							Position:      2,
							Name:          "Test Stop 4",
							Description:   "Test Description 4",
							WorkingHours:  []domain.WorkingHours{{OpensAt: new(10), ClosesAt: new(20)}},
							Coordinates:   domain.Coordinates{Latitude: 56.0539, Longitude: 37.9208},
							ArrivalTime:   time.Date(2026, time.November, 15, 11, 0, 0, 0, time.UTC),
							DepartureTime: time.Date(2026, time.November, 15, 12, 0, 0, 0, time.UTC),
						},
					},
					Legs: []domain.RouteLeg{
						{
							FromStopID: 1,
							ToStopID:   2,
							TravelMode: domain.TravelModeWalking,
							Distance:   1500,
							Duration:   time.Minute + 30*time.Second,
						},
					},
				},
			},
		},
	)
	require.NoError(t, err)
	require.NotNil(t, createdRoute)
	assert.Len(t, createdRoute.Days, 2)
	assert.Len(t, createdRoute.Days[0].Stops, 2)
	assert.Len(t, createdRoute.Days[1].Stops, 2)
	assert.Len(t, createdRoute.Days[0].Legs, 1)
	assert.Len(t, createdRoute.Days[1].Legs, 1)
}

func TestCreateOpeningHoursQuery_IncludesIsClosed(t *testing.T) {
	// Regression guard: the opening-hours insert must bind the is_closed flag
	// ($4) and return it from the database, otherwise scanning the closed state
	// into the result fails and the closed flag is silently dropped.
	require.Contains(t, createOpeningHoursQuery, "VALUES($1, $2, $3, $4)")
	require.Contains(t, createOpeningHoursQuery, "RETURNING opens_at,\n\tcloses_at,\n\tis_closed")
}

func TestDurationToSeconds(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		expected int64
	}{
		{"zero duration", 0, 0},
		{"1 second", time.Second, 1},
		{"1 minute", time.Minute, 60},
		{"1 hour", time.Hour, 3600},
		{"1 day", 24 * time.Hour, 86400},
		{"1 minute 30 seconds", time.Minute + 30*time.Second, 90},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := durationToSeconds(tt.duration)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDurationFromSeconds(t *testing.T) {
	tests := []struct {
		name     string
		seconds  int64
		expected time.Duration
	}{
		{"zero seconds", 0, 0},
		{"1 second", 1, time.Second},
		{"60 seconds", 60, time.Minute},
		{"3600 seconds", 3600, time.Hour},
		{"86400 seconds", 86400, 24 * time.Hour},
		{"90 seconds", 90, time.Minute + 30*time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := durationFromSeconds(tt.seconds)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRoutesRepository_CreateRoute_BeginError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	routesRepository := NewRoutesRepository(mockPool)

	tripID := int64(1)

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, errBeginError)

	route, err := routesRepository.CreateRoute(context.Background(), int64(1), &domain.Trip{ID: tripID}, &domain.RouteCreate{
		Status: domain.RouteStatusGenerated,
	})

	require.ErrorIs(t, err, errBeginError)
	assert.Nil(t, route)
}

// BUG(T2): commit errors are swallowed by `defer tx.Commit(ctx)`. A caller can
// receive a successful route even when the transaction was never committed.
func TestRoutesRepository_CreateRoute_CommitError_Bug2(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRow := mocks.NewMockRow(ctrl)
	routesRepository := NewRoutesRepository(mockPool)

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)
	mockTx.EXPECT().
		QueryRow(gomock.Any(), createRouteQuery, gomock.Any(), gomock.Any(), gomock.Any()).
		Return(mockRow)
	mockRow.EXPECT().
		Scan(anyArgs(7)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1
			*destinations[1].(*int64) = 1
			*destinations[2].(*int64) = 1
			*destinations[3].(*int64) = 1
			*destinations[4].(*domain.RouteStatus) = domain.RouteStatusGenerated
			*destinations[5].(*time.Time) = time.Now()
			*destinations[6].(*time.Time) = time.Now()
			return nil
		})
	mockTx.EXPECT().Commit(gomock.Any()).Return(errCommitError)

	createdRoute, err := routesRepository.CreateRoute(
		context.Background(),
		1,
		&domain.Trip{ID: 1, Version: 1},
		&domain.RouteCreate{Status: domain.RouteStatusGenerated},
	)

	require.ErrorIs(t, err, errCommitError, "a failed commit must not be reported as success")
	assert.Nil(t, createdRoute)
}

// BUG(T3): leg stop positions are looked up in a map without checking whether
// the position exists. Unknown positions silently become stop_id = 0.
func TestRoutesRepository_CreateRoute_UnknownLegStopPosition_Bug3(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRouteRow := mocks.NewMockRow(ctrl)
	mockDayRow := mocks.NewMockRow(ctrl)
	mockStopRow := mocks.NewMockRow(ctrl)
	routesRepository := NewRoutesRepository(mockPool)

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)

	mockTx.EXPECT().
		QueryRow(gomock.Any(), createRouteQuery, gomock.Any(), gomock.Any(), gomock.Any()).
		Return(mockRouteRow)
	mockRouteRow.EXPECT().
		Scan(anyArgs(7)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1
			*destinations[1].(*int64) = 1
			*destinations[2].(*int64) = 1
			*destinations[3].(*int64) = 1
			*destinations[4].(*domain.RouteStatus) = domain.RouteStatusGenerated
			*destinations[5].(*time.Time) = time.Now()
			*destinations[6].(*time.Time) = time.Now()
			return nil
		})

	mockTx.EXPECT().
		QueryRow(gomock.Any(), createRouteDayQuery, gomock.Any(), gomock.Any(), gomock.Any()).
		Return(mockDayRow)
	mockDayRow.EXPECT().
		Scan(anyArgs(3)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1
			*destinations[1].(*time.Time) = time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC)
			*destinations[2].(*int64) = 1
			return nil
		})

	mockTx.EXPECT().
		QueryRow(gomock.Any(), createRouteStopQuery, gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(mockStopRow)
	mockStopRow.EXPECT().
		Scan(anyArgs(16)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1
			*destinations[1].(*int64) = 1
			*destinations[2].(*int64) = 1
			*destinations[3].(*string) = "Test Stop"
			*destinations[4].(*string) = "Test Description"
			*destinations[5].(*[]domain.Category) = []domain.Category{domain.CategoryMuseum}
			*destinations[6].(*[]domain.Interest) = []domain.Interest{domain.InterestHistory}
			*destinations[7].(*string) = "Test Address"
			*destinations[8].(**string) = nil
			*destinations[9].(**string) = nil
			*destinations[10].(*int) = 60
			*destinations[11].(*domain.OpeningHoursStatus) = domain.OpeningHoursStatusKnown
			*destinations[12].(*float64) = 55.7539
			*destinations[13].(*float64) = 37.6208
			*destinations[14].(*time.Time) = time.Date(2026, time.November, 14, 9, 0, 0, 0, time.UTC)
			*destinations[15].(*time.Time) = time.Date(2026, time.November, 14, 10, 0, 0, 0, time.UTC)
			return nil
		})

	// The leg creation should not be called - error should be returned earlier
	mockTx.EXPECT().Rollback(gomock.Any()).Return(nil)

	createdRoute, err := routesRepository.CreateRoute(
		context.Background(),
		1,
		&domain.Trip{ID: 1, Version: 1},
		&domain.RouteCreate{
			Status: domain.RouteStatusGenerated,
			Days: []domain.RouteDay{
				{
					Date:      time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC),
					DayNumber: 1,
					Stops: []domain.RouteStop{
						{
							PlaceID:       1,
							Position:      1,
							Name:          "Test Stop",
							Description:   "Test Description",
							Categories:    []domain.Category{domain.CategoryMuseum},
							Interests:     []domain.Interest{domain.InterestHistory},
							Address:       "Test Address",
							Coordinates:   domain.Coordinates{Latitude: 55.7539, Longitude: 37.6208},
							ArrivalTime:   time.Date(2026, time.November, 14, 9, 0, 0, 0, time.UTC),
							DepartureTime: time.Date(2026, time.November, 14, 10, 0, 0, 0, time.UTC),
						},
					},
					Legs: []domain.RouteLeg{
						{
							FromStopID: 1,
							ToStopID:   99, // no stop with this position exists
							TravelMode: domain.TravelModeWalking,
							Distance:   1000,
							Duration:   time.Minute,
						},
					},
				},
			},
		},
	)

	require.Error(t, err, "a leg referencing an unknown stop position must be rejected")
	assert.Nil(t, createdRoute)
	assert.Contains(t, err.Error(), "unknown to stop position 99")
}

// BUG(T3): the same unchecked map lookup exists for the leg's from-stop. An
// unknown from position must be rejected and the transaction rolled back.
func TestRoutesRepository_CreateRoute_UnknownFromStopPosition_Bug3b(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRouteRow := mocks.NewMockRow(ctrl)
	mockDayRow := mocks.NewMockRow(ctrl)
	mockStopRow := mocks.NewMockRow(ctrl)
	routesRepository := NewRoutesRepository(mockPool)

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)

	mockTx.EXPECT().
		QueryRow(gomock.Any(), createRouteQuery, gomock.Any(), gomock.Any(), gomock.Any()).
		Return(mockRouteRow)
	mockRouteRow.EXPECT().
		Scan(anyArgs(7)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1
			*destinations[1].(*int64) = 1
			*destinations[2].(*int64) = 1
			*destinations[3].(*int64) = 1
			*destinations[4].(*domain.RouteStatus) = domain.RouteStatusGenerated
			*destinations[5].(*time.Time) = time.Now()
			*destinations[6].(*time.Time) = time.Now()
			return nil
		})

	mockTx.EXPECT().
		QueryRow(gomock.Any(), createRouteDayQuery, gomock.Any(), gomock.Any(), gomock.Any()).
		Return(mockDayRow)
	mockDayRow.EXPECT().
		Scan(anyArgs(3)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1
			*destinations[1].(*time.Time) = time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC)
			*destinations[2].(*int64) = 1
			return nil
		})

	mockTx.EXPECT().
		QueryRow(gomock.Any(), createRouteStopQuery, gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(mockStopRow)
	mockStopRow.EXPECT().
		Scan(anyArgs(16)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1
			*destinations[2].(*int64) = 1
			return nil
		})

	// The leg creation must not be attempted and the transaction must be
	// rolled back before returning the error.
	mockTx.EXPECT().Rollback(gomock.Any()).Return(nil)

	createdRoute, err := routesRepository.CreateRoute(
		context.Background(),
		1,
		&domain.Trip{ID: 1, Version: 1},
		&domain.RouteCreate{
			Status: domain.RouteStatusGenerated,
			Days: []domain.RouteDay{
				{
					Date:      time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC),
					DayNumber: 1,
					Stops: []domain.RouteStop{
						{PlaceID: 1, Position: 1, Name: "Test Stop", Description: "Test Description", Address: "Test Address"},
					},
					Legs: []domain.RouteLeg{
						{
							FromStopID: 99, // no stop with this position exists
							ToStopID:   1,
							TravelMode: domain.TravelModeWalking,
							Distance:   1000,
							Duration:   time.Minute,
						},
					},
				},
			},
		},
	)

	require.Error(t, err, "a leg referencing an unknown from-stop position must be rejected")
	assert.Nil(t, createdRoute)
	assert.Contains(t, err.Error(), "unknown from stop position 99")
}

// This is the positive counterpart of Bug3: when every leg position is known,
// the repository must translate trip positions into the database stop IDs, not
// pass the positions through unchanged.
func TestRoutesRepository_CreateRoute_MapsLegPositionsToDatabaseStopIDs(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockPool := mocks.NewMockPool(ctrl)
	mockTx := mocks.NewMockTx(ctrl)
	mockRouteRow := mocks.NewMockRow(ctrl)
	mockDayRow := mocks.NewMockRow(ctrl)
	stopRows := map[int]*mocks.MockRow{1: mocks.NewMockRow(ctrl), 2: mocks.NewMockRow(ctrl)}
	mockLegRow := mocks.NewMockRow(ctrl)
	routesRepository := NewRoutesRepository(mockPool)

	mockPool.EXPECT().OpTimeout().Return(5 * time.Second)
	mockPool.EXPECT().Begin(gomock.Any()).Return(mockTx, nil)

	mockTx.EXPECT().
		QueryRow(gomock.Any(), createRouteQuery, gomock.Any(), gomock.Any(), gomock.Any()).
		Return(mockRouteRow)
	mockRouteRow.EXPECT().
		Scan(anyArgs(7)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1
			*destinations[1].(*int64) = 1
			*destinations[2].(*int64) = 1
			*destinations[3].(*int64) = 1
			*destinations[4].(*domain.RouteStatus) = domain.RouteStatusGenerated
			*destinations[5].(*time.Time) = time.Now()
			*destinations[6].(*time.Time) = time.Now()
			return nil
		})

	mockTx.EXPECT().
		QueryRow(gomock.Any(), createRouteDayQuery, gomock.Any(), gomock.Any(), gomock.Any()).
		Return(mockDayRow)
	mockDayRow.EXPECT().
		Scan(anyArgs(3)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1
			*destinations[1].(*time.Time) = time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC)
			*destinations[2].(*int64) = 1
			return nil
		})

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			createRouteStopQuery,
			gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(),
			gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(),
			gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(),
			gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(),
		).
		Times(2).
		DoAndReturn(func(_ context.Context, _ string, args ...any) core_postgres_pool.Row {
			position := args[2].(int)
			return stopRows[position]
		})

	for position, databaseStopID := range map[int]int64{1: 10, 2: 20} {
		stopRows[position].EXPECT().
			Scan(anyArgs(16)...).
			DoAndReturn(func(destinations ...any) error {
				*destinations[0].(*int64) = databaseStopID
				*destinations[1].(*int64) = int64(position)
				*destinations[2].(*int) = position
				*destinations[3].(*string) = "Stop"
				*destinations[4].(*string) = "Description"
				*destinations[5].(*[]domain.Category) = []domain.Category{domain.CategoryMuseum}
				*destinations[6].(*[]domain.Interest) = []domain.Interest{domain.InterestHistory}
				*destinations[7].(*string) = "Address"
				*destinations[8].(**string) = nil
				*destinations[9].(**string) = nil
				*destinations[10].(*int) = 60
				*destinations[11].(*domain.OpeningHoursStatus) = domain.OpeningHoursStatusKnown
				*destinations[12].(*float64) = 55.7539
				*destinations[13].(*float64) = 37.6208
				*destinations[14].(*time.Time) = time.Date(2026, time.November, 14, 9, 0, 0, 0, time.UTC)
				*destinations[15].(*time.Time) = time.Date(2026, time.November, 14, 10, 0, 0, 0, time.UTC)
				return nil
			})
	}

	mockTx.EXPECT().
		QueryRow(
			gomock.Any(),
			createRouteLegQuery,
			gomock.Any(), // route day ID
			gomock.Any(), // from stop ID
			gomock.Any(), // to stop ID
			gomock.Any(), // travel mode
			gomock.Any(), // distance
			gomock.Any(), // duration
		).
		DoAndReturn(func(_ context.Context, _ string, args ...any) core_postgres_pool.Row {
			assert.Equal(t, 10, args[1], "position 1 must map to database stop ID 10")
			assert.Equal(t, 20, args[2], "position 2 must map to database stop ID 20")
			return mockLegRow
		})
	mockLegRow.EXPECT().
		Scan(anyArgs(6)...).
		DoAndReturn(func(destinations ...any) error {
			*destinations[0].(*int64) = 1
			*destinations[1].(*int64) = 10
			*destinations[2].(*int64) = 20
			*destinations[3].(*domain.TravelMode) = domain.TravelModeWalking
			*destinations[4].(*int64) = 1000
			*destinations[5].(*int64) = 60
			return nil
		})
	mockTx.EXPECT().Commit(gomock.Any()).Return(nil)

	createdRoute, err := routesRepository.CreateRoute(
		context.Background(),
		1,
		&domain.Trip{ID: 1, Version: 1},
		&domain.RouteCreate{
			Status: domain.RouteStatusGenerated,
			Days: []domain.RouteDay{{
				Date:      time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC),
				DayNumber: 1,
				Stops: []domain.RouteStop{
					{PlaceID: 1, Position: 1, Name: "Stop", Description: "Description", Address: "Address"},
					{PlaceID: 2, Position: 2, Name: "Stop", Description: "Description", Address: "Address"},
				},
				Legs: []domain.RouteLeg{{
					FromStopID: 1,
					ToStopID:   2,
					TravelMode: domain.TravelModeWalking,
					Distance:   1000,
					Duration:   time.Minute,
				}},
			}},
		},
	)

	require.NoError(t, err)
	require.NotNil(t, createdRoute)
	require.Len(t, createdRoute.Days[0].Legs, 1)
	assert.Equal(t, 10, createdRoute.Days[0].Legs[0].FromStopID)
	assert.Equal(t, 20, createdRoute.Days[0].Legs[0].ToStopID)
}
