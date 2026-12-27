//go:build integration

package routes_postgres_repository

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
)

// routeWithManyStops builds a one-day route whose day has stopsAmount stops,
// each with one opening-hours interval. TripMate is a one-day-trip product, so
// this shape is what a real generated route looks like apart from its size.
func routeWithManyStops(stopsAmount int) *domain.RouteCreate {
	date := futureRouteDayDate(1)
	stops := make([]domain.RouteStop, 0, stopsAmount)
	for stopInd := 1; stopInd <= stopsAmount; stopInd++ {
		opensAt, closesAt := 540, 1080
		stops = append(stops, domain.RouteStop{
			PlaceID:              int64(stopInd),
			Position:             stopInd,
			Name:                 fmt.Sprintf("Stop %d", stopInd),
			Description:          "Description",
			Categories:           []domain.Category{domain.CategoryMuseum},
			Interests:            []domain.Interest{domain.InterestHistory},
			Address:              "Address",
			VisitDurationMinutes: 60,
			OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
			WorkingHours: []domain.WorkingHours{
				{
					Date:     date,
					OpensAt:  &opensAt,
					ClosesAt: &closesAt,
				},
			},
			Coordinates:   domain.Coordinates{Latitude: 55.7539, Longitude: 37.6208},
			ArrivalTime:   date.Add(time.Duration(stopInd) * time.Hour),
			DepartureTime: date.Add(time.Duration(stopInd)*time.Hour + 30*time.Minute),
		})
	}

	return &domain.RouteCreate{
		Status: domain.RouteStatusGenerated,
		Days: []domain.RouteDay{
			{
				Date:      date,
				DayNumber: 1,
				Stops:     stops,
			},
		},
	}
}

// TestRoutesRepository_GetRoute_ConcurrentRequestsDoNotStarvePool reproduces a
// connection-pool starvation in GetRoute: it keeps the route-day rows and the
// route-stop rows open while issuing the nested opening-hours queries. Each
// request therefore holds one pooled connection and waits for another. With
// pgxpool's MaxConns (50, see core/repository/postgres/pool/pgx/pool.go) requests
// in flight, every connection is held by an outer rows iterator and every
// request blocks until its context expires.
func TestRoutesRepository_GetRoute_ConcurrentRequestsDoNotStarvePool(t *testing.T) {
	checkIfDatabaseIsDirty(t)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	routesRepository := NewRoutesRepository(poolForIntegrationTesting)
	trip := newTripForRoutes(t, ctx)

	createdRoute, err := routesRepository.CreateRoute(ctx, trip.OwnerID, trip, routeWithManyStops(40))
	require.NoError(t, err)
	require.NotNil(t, createdRoute)

	// pgxpool.MaxConns is 50, so 50 concurrent requests can hold every pooled
	// connection in the outer rows iterators.
	const concurrentRequests = 50

	var wg sync.WaitGroup

	failures := make(chan error, concurrentRequests)
	start := make(chan struct{})

	for range concurrentRequests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start

			requestCtx, requestCancel := context.WithTimeout(ctx, 3*time.Second)
			defer requestCancel()

			_, err := routesRepository.GetRoute(requestCtx, trip.ID, createdRoute.ID)
			failures <- err
		}()
	}

	close(start)
	wg.Wait()
	close(failures)

	failed := 0
	for err := range failures {
		if err != nil {
			failed++
			t.Logf("concurrent GetRoute failed: %v", err)
		}
	}

	require.Zero(t, failed, "%d of %d concurrent GetRoute requests failed", failed, concurrentRequests)
}
