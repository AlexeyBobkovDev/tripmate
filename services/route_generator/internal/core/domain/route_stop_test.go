package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

// opening_hours_status is persisted as an enum, but Validate never checks it:
// any string passes and only fails later when it reaches the database.
func TestRouteStop_Validate_RejectsUnknownOpeningHoursStatus(t *testing.T) {
	stop := validStop(time.Now().Add(24 * time.Hour))
	stop.OpeningHoursStatus = OpeningHoursStatus("sometimes-open")

	require.ErrorIs(t, stop.Validate(), core_errors.ErrUnsupportedOpeningHoursStatus)
}

func TestRouteStop_Validate(t *testing.T) {
	futureDate := time.Now().Add(24 * time.Hour)

	websiteURL := "https://stop.example.com"
	emptyWebsiteURL := ""
	malformedWebsiteURL := "not-a-url"
	invalidPhone := "12345"
	validStop := RouteStop{
		PlaceID:              1,
		Position:             1,
		Name:                 "Stop",
		Description:          "Stop description",
		Interests:            []Interest{InterestHistory},
		Address:              "Some stop address",
		WebsiteURL:           &websiteURL,
		VisitDurationMinutes: 60,
		Coordinates:          Coordinates{Latitude: 55.7539, Longitude: 37.6208},
		ArrivalTime:          futureDate.Add(time.Hour),
		DepartureTime:        futureDate.Add(2 * time.Hour),
		OpeningHoursStatus:   OpeningHoursStatusKnown,
	}

	tests := []struct {
		wantErr error
		mutate  func(*RouteStop)
		name    string
	}{
		{name: "valid stop"},

		{name: "invalid place ID", mutate: func(s *RouteStop) { s.PlaceID = 0 }, wantErr: core_errors.ErrInvalidID},
		{name: "invalid position", mutate: func(s *RouteStop) { s.Position = 0 }, wantErr: core_errors.ErrInvalidRouteStopPosition},
		{name: "invalid name", mutate: func(s *RouteStop) { s.Name = "" }, wantErr: core_errors.ErrInvalidRouteStopName},
		{name: "invalid description", mutate: func(s *RouteStop) { s.Description = "" }, wantErr: core_errors.ErrInvalidRouteStopDescription},
		{name: "invalid categories", mutate: func(s *RouteStop) { s.Categories = []Category{"unsupported"} }, wantErr: core_errors.ErrUnsupportedCategory},
		{name: "invalid interests", mutate: func(s *RouteStop) { s.Interests = []Interest{"unsupported"} }, wantErr: core_errors.ErrUnsupportedInterest},
		{name: "empty address", mutate: func(s *RouteStop) { s.Address = "" }, wantErr: core_errors.ErrInvalidAddress},
		{name: "empty website URL", mutate: func(s *RouteStop) { s.WebsiteURL = &emptyWebsiteURL }, wantErr: core_errors.ErrInvalidWebsiteURL},
		{name: "malformed website URL", mutate: func(s *RouteStop) { s.WebsiteURL = &malformedWebsiteURL }, wantErr: core_errors.ErrInvalidWebsiteURL},
		{name: "invalid phone", mutate: func(s *RouteStop) { s.Phone = &invalidPhone }, wantErr: core_errors.ErrInvalidPhoneNumber},
		{name: "negative visit duration", mutate: func(s *RouteStop) { s.VisitDurationMinutes = -1 }, wantErr: core_errors.ErrInvalidRouteStopVisitDurationMinutes},
		{name: "invalid opening hours", mutate: func(s *RouteStop) { s.WorkingHours = []WorkingHours{{OpensAt: new(18), ClosesAt: new(9)}} }, wantErr: core_errors.ErrInvalidRouteStopOpeningHours},
		{name: "invalid coordinates", mutate: func(s *RouteStop) { s.Coordinates = Coordinates{Latitude: 91, Longitude: 37.6208} }, wantErr: core_errors.ErrInvalidLatitude},
		{name: "zero arrival time", mutate: func(s *RouteStop) { s.ArrivalTime = time.Time{} }, wantErr: core_errors.ErrInvalidRouteArrivalTime},
		{name: "zero departure time", mutate: func(s *RouteStop) { s.DepartureTime = time.Time{} }, wantErr: core_errors.ErrInvalidRouteDepartureTime},
		{name: "arrival after departure", mutate: func(s *RouteStop) { s.DepartureTime = s.ArrivalTime.Add(-time.Hour) }, wantErr: core_errors.ErrInvalidRouteStopDatesOrder},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stop := validStop
			if tt.mutate != nil {
				tt.mutate(&stop)
			}
			err := stop.Validate()
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}
