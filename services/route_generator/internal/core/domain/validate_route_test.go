package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

func TestValidateRouteDistance(t *testing.T) {
	tests := []struct {
		want     error
		name     string
		distance int
	}{
		{name: "positive distance", distance: 1},
		{name: "typical leg distance", distance: 1234},
		{name: "zero distance", distance: 0, want: core_errors.ErrInvalidRouteDistance},
		{name: "negative distance", distance: -1, want: core_errors.ErrInvalidRouteDistance},
		{name: "negative typical distance", distance: -1234, want: core_errors.ErrInvalidRouteDistance},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRouteDistance(tt.distance)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateRouteDuration(t *testing.T) {
	tests := []struct {
		want     error
		name     string
		duration time.Duration
	}{
		{name: "positive duration", duration: time.Minute},
		{name: "typical leg duration", duration: 45 * time.Minute},
		{name: "zero duration", duration: 0, want: core_errors.ErrInvalidRouteDuration},
		{name: "negative duration", duration: -time.Minute, want: core_errors.ErrInvalidRouteDuration},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRouteDuration(tt.duration)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateRouteStatus(t *testing.T) {
	tests := []struct {
		want       error
		name       string
		tripStatus RouteStatus
	}{
		{name: "generated", tripStatus: RouteStatusGenerated},
		{name: "edited", tripStatus: RouteStatusEdited},
		{name: "empty status", tripStatus: RouteStatus(""), want: core_errors.ErrUnsupportedRouteStatus},
		{name: "unsupported status", tripStatus: "planned", want: core_errors.ErrUnsupportedRouteStatus},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRouteStatus(tt.tripStatus)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateRouteDays(t *testing.T) {
	futureDate := time.Now().Add(24 * time.Hour)

	websiteURL := "https://stop.example.com"

	validStop := RouteStop{
		PlaceID:              1,
		Position:             1,
		Name:                 "Stop",
		Description:          "Stop description",
		Address:              "Some stop address",
		WebsiteURL:           &websiteURL,
		Coordinates:          Coordinates{Latitude: 55.7539, Longitude: 37.6208},
		VisitDurationMinutes: 60,
		ArrivalTime:          futureDate.Add(time.Hour),
		DepartureTime:        futureDate.Add(2 * time.Hour),
		OpeningHoursStatus:   OpeningHoursStatusKnown,
	}

	secondValidStop := validStop

	secondValidStop.PlaceID = 2
	secondValidStop.Position = 2

	validLeg := RouteLeg{
		ID:         1,
		FromStopID: 1,
		ToStopID:   2,
		TravelMode: TravelModeWalking,
		Distance:   5,
		Duration:   10 * time.Minute,
	}

	validDay := RouteDay{
		ID:        1,
		Date:      futureDate,
		DayNumber: 1,
		Stops:     []RouteStop{validStop, secondValidStop},
		Legs:      []RouteLeg{validLeg},
	}

	tests := []struct {
		want error
		name string
		days []RouteDay
	}{
		{name: "no days", days: nil, want: core_errors.ErrInvalidRouteDaysAmount},
		{name: "empty days", days: []RouteDay{}, want: core_errors.ErrInvalidRouteDaysAmount},
		{name: "single valid day", days: []RouteDay{validDay}},
		{name: "multiple valid days", days: []RouteDay{validDay, validDay}},
		{name: "first day has no stops", days: []RouteDay{{ID: 1, Date: futureDate, DayNumber: 1}}, want: core_errors.ErrInvalidRouteDayStopsAmount},

		{name: "second day has invalid leg", days: []RouteDay{validDay, {ID: 2, Date: futureDate, DayNumber: 2, Stops: []RouteStop{validStop, secondValidStop}, Legs: []RouteLeg{{ID: 1, FromStopID: 1, ToStopID: 2, TravelMode: "unknown", Distance: 5, Duration: time.Minute}}}}, want: core_errors.ErrUnsupportedRouteTravelMode},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRouteDays(tt.days)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateRouteStopPosition(t *testing.T) {
	tests := []struct {
		want     error
		name     string
		position int
	}{
		{name: "first position", position: 1},
		{name: "typical position", position: 3},
		{name: "zero position", position: 0, want: core_errors.ErrInvalidRouteStopPosition},
		{name: "negative position", position: -1, want: core_errors.ErrInvalidRouteStopPosition},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRouteStopPosition(tt.position)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateRouteStopName(t *testing.T) {
	tests := []struct {
		want     error
		name     string
		stopName string
	}{
		{name: "valid name", stopName: "Eiffel Tower"},
		{name: "unicode name", stopName: "Московский Кремль"},
		{name: "single rune", stopName: "A"},
		{name: "empty name", stopName: "", want: core_errors.ErrInvalidRouteStopName},
		{name: "whitespace name is not trimmed and has runes", stopName: " ", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRouteStopName(tt.stopName)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateRouteStopDescription(t *testing.T) {
	tests := []struct {
		want        error
		name        string
		description string
	}{
		{name: "empty description is invalid", description: "", want: core_errors.ErrInvalidRouteStopDescription},
		{name: "short description", description: "Historic monument"},
		{name: "long description", description: "A very long description of the historic monument that visitors should read before arrival at the destination stop of the day"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRouteStopDescription(tt.description)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateArrivalTime(t *testing.T) {
	tests := []struct {
		arrivalTime time.Time
		want        error
		name        string
	}{
		{name: "future arrival time", arrivalTime: time.Now().Add(time.Hour)},
		{name: "zero arrival time", arrivalTime: time.Time{}, want: core_errors.ErrInvalidRouteArrivalTime},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateArrivalTime(tt.arrivalTime)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateDepartureTime(t *testing.T) {
	tests := []struct {
		departureTime time.Time
		want          error
		name          string
	}{
		{name: "future departure time", departureTime: time.Now().Add(2 * time.Hour)},
		{name: "zero departure time", departureTime: time.Time{}, want: core_errors.ErrInvalidRouteDepartureTime},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDepartureTime(tt.departureTime)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateRouteStopTimesOrder(t *testing.T) {
	base := time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)

	tests := []struct {
		arrivalTime   time.Time
		departureTime time.Time
		want          error
		name          string
		visitDuration int
	}{
		{name: "valid stop", arrivalTime: base, visitDuration: 30, departureTime: base.Add(2 * time.Hour)},
		{name: "visit duration fits into departure time", arrivalTime: base, visitDuration: 30, departureTime: base.Add(90 * time.Minute)},
		{name: "exact fit", arrivalTime: base, visitDuration: 60, departureTime: base.Add(time.Hour)},
		{name: "zero visit duration", arrivalTime: base, visitDuration: 0, departureTime: base},
		{name: "negative visit duration", arrivalTime: base, visitDuration: -1, departureTime: base.Add(2 * time.Hour), want: core_errors.ErrInvalidRouteStopDatesOrder},
		{name: "arrival after departure", arrivalTime: base.Add(time.Hour), visitDuration: 30, departureTime: base, want: core_errors.ErrInvalidRouteStopDatesOrder},
		{name: "visit does not fit", arrivalTime: base, visitDuration: 61, departureTime: base.Add(time.Hour), want: core_errors.ErrInvalidRouteStopDatesOrder},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRouteStopTimesOrder(tt.arrivalTime, tt.visitDuration, tt.departureTime)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateRouteDayDate(t *testing.T) {
	tests := []struct {
		date time.Time
		want error
		name string
	}{
		{name: "future date", date: time.Now().Add(24 * time.Hour)},
		{name: "zero date", date: time.Time{}, want: core_errors.ErrInvalidRouteDayDate},
		{name: "past date", date: time.Now().Add(-24 * time.Hour), want: core_errors.ErrInvalidRouteDayDate},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRouteDayDate(tt.date)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

// A route day date is a calendar date: generateItinerary builds it as
// midnight. Comparing it as an instant against time.Now() rejects the current
// day for its whole length, so a route generated for today can never be valid.
func TestValidateRouteDayDate_AcceptsTheCurrentDay(t *testing.T) {
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	require.NoError(t, validateRouteDayDate(today), "a route day on the current calendar date is not in the past")
}

func TestValidateRouteDayDayNumber(t *testing.T) {
	tests := []struct {
		want      error
		name      string
		dayNumber int
	}{
		{name: "first day", dayNumber: 1},
		{name: "typical day number", dayNumber: 3},
		{name: "zero day number", dayNumber: 0, want: core_errors.ErrInvalidRouteDayDayNumber},
		{name: "negative day number", dayNumber: -1, want: core_errors.ErrInvalidRouteDayDayNumber},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRouteDayDayNumber(tt.dayNumber)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateStopsAndLegs(t *testing.T) {
	futureDate := time.Now().Add(24 * time.Hour)

	newStop := func(id int) RouteStop {
		websiteURL := "https://stop.example.com"

		return RouteStop{
			PlaceID:       int64(id),
			Position:      id,
			Name:          "Stop",
			Description:   "Stop description",
			Address:       "Some stop address",
			WebsiteURL:    &websiteURL,
			Coordinates:   Coordinates{Latitude: 55.7539, Longitude: 37.6208},
			ArrivalTime:   futureDate.Add(time.Duration(id) * time.Hour),
			DepartureTime: futureDate.Add(time.Duration(id+1) * time.Hour),
		}
	}

	newLeg := func(id, fromStopID, toStopID int64) RouteLeg {
		return RouteLeg{
			ID:         id,
			FromStopID: fromStopID,
			ToStopID:   toStopID,
			TravelMode: TravelModeWalking,
			Distance:   5,
			Duration:   10 * time.Minute,
		}
	}

	tests := []struct {
		want  error
		name  string
		stops []RouteStop
		legs  []RouteLeg
	}{
		{name: "no stops and no legs", stops: nil, legs: nil},
		{name: "single stop without legs", stops: []RouteStop{newStop(1)}},
		{name: "two stops with valid leg", stops: []RouteStop{newStop(1), newStop(2)}, legs: []RouteLeg{newLeg(1, 1, 2)}},
		{name: "multiple stops with chained legs", stops: []RouteStop{newStop(1), newStop(2), newStop(3)}, legs: []RouteLeg{newLeg(1, 1, 2), newLeg(2, 2, 3)}},
		{name: "duplicate stop ids", stops: []RouteStop{newStop(1), newStop(1)}, want: core_errors.ErrDuplicateRouteStopID},
		{name: "leg with same from and to stop", stops: []RouteStop{newStop(1)}, legs: []RouteLeg{newLeg(1, 1, 1)}, want: core_errors.ErrInvalidRouteLegStopReference},
		{name: "leg with unknown from stop", stops: []RouteStop{newStop(1)}, legs: []RouteLeg{newLeg(1, 2, 1)}, want: core_errors.ErrInvalidRouteLegStopReference},
		{name: "leg with unknown to stop", stops: []RouteStop{newStop(1)}, legs: []RouteLeg{newLeg(1, 1, 2)}, want: core_errors.ErrInvalidRouteLegStopReference},
		{name: "leg without any stops", stops: nil, legs: []RouteLeg{newLeg(1, 1, 2)}, want: core_errors.ErrInvalidRouteLegStopReference},
		{name: "duplicate stop ids take precedence over invalid leg", stops: []RouteStop{newStop(1), newStop(1)}, legs: []RouteLeg{newLeg(1, 1, 2)}, want: core_errors.ErrDuplicateRouteStopID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateStopsAndLegs(tt.stops, tt.legs)
			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
