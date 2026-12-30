package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

func validRoute() *Route {
	return &Route{
		Status: RouteStatusGenerated,
		Days:   []RouteDay{validRouteDay(time.Now().Add(24 * time.Hour))},
	}
}

func validRouteDay(futureDate time.Time) RouteDay {
	websiteURL := "https://stop.example.com"

	secondValidStop := validStop(futureDate)

	secondValidStop.PlaceID = 2
	secondValidStop.Position = 2

	return RouteDay{
		ID:        1,
		Date:      futureDate,
		DayNumber: 1,
		Stops: []RouteStop{
			{
				PlaceID:              1,
				Position:             1,
				Name:                 "Stop",
				Description:          "Stop description",
				Interests:            []Interest{InterestHistory},
				Address:              "Some stop address",
				WebsiteURL:           &websiteURL,
				Coordinates:          Coordinates{Latitude: 55.7539, Longitude: 37.6208},
				VisitDurationMinutes: 60,
				ArrivalTime:          futureDate.Add(time.Hour),
				DepartureTime:        futureDate.Add(2 * time.Hour),
				OpeningHoursStatus:   OpeningHoursStatusKnown,
			},
			secondValidStop,
		},
		Legs: []RouteLeg{
			{
				ID:         1,
				FromStopID: 1,
				ToStopID:   2,
				TravelMode: TravelModeWalking,
				Distance:   5,
				Duration:   10 * time.Minute,
			},
		},
	}
}

func validStop(futureDate time.Time) RouteStop {
	websiteURL := "https://stop.example.com"

	return RouteStop{
		PlaceID:              1,
		Position:             1,
		Name:                 "Stop",
		Description:          "Stop description",
		Interests:            []Interest{InterestHistory},
		Address:              "Some stop address",
		WebsiteURL:           &websiteURL,
		Coordinates:          Coordinates{Latitude: 55.7539, Longitude: 37.6208},
		VisitDurationMinutes: 60,
		ArrivalTime:          futureDate.Add(time.Hour),
		DepartureTime:        futureDate.Add(2 * time.Hour),
		OpeningHoursStatus:   OpeningHoursStatusKnown,
	}
}

func TestRoute_Validate(t *testing.T) {
	tests := []struct {
		wantErr error
		mutate  func(*Route)
		name    string
	}{
		{name: "valid route"},
		{name: "unsupported status", mutate: func(r *Route) { r.Status = "planned" }, wantErr: core_errors.ErrUnsupportedRouteStatus},
		{name: "no days", mutate: func(r *Route) { r.Days = nil }, wantErr: core_errors.ErrInvalidRouteDaysAmount},
		{name: "day without stops", mutate: func(r *Route) { r.Days = []RouteDay{{ID: 1, Date: time.Now().Add(24 * time.Hour), DayNumber: 1}} }, wantErr: core_errors.ErrInvalidRouteDayStopsAmount},
		{name: "day with invalid stop", mutate: func(r *Route) {
			r.Days[0].Stops[0].Position = 0
		}, wantErr: core_errors.ErrInvalidRouteStopPosition},
		{name: "day with invalid date", mutate: func(r *Route) {
			r.Days = []RouteDay{{ID: 1, Date: time.Time{}, DayNumber: 1, Stops: validRouteDay(time.Now().Add(24 * time.Hour)).Stops, Legs: validRouteDay(time.Now().Add(24 * time.Hour)).Legs}}
		}, wantErr: core_errors.ErrInvalidRouteDayDate},
		{name: "day with invalid day number", mutate: func(r *Route) {
			r.Days = []RouteDay{{ID: 1, Date: time.Now().Add(24 * time.Hour), DayNumber: 0, Stops: validRouteDay(time.Now().Add(24 * time.Hour)).Stops, Legs: validRouteDay(time.Now().Add(24 * time.Hour)).Legs}}
		}, wantErr: core_errors.ErrInvalidRouteDayDayNumber},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			route := validRoute()
			if tt.mutate != nil {
				tt.mutate(route)
			}
			err := route.Validate()
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}
