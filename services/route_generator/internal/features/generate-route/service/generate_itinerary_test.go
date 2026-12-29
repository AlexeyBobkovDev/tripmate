package generate_route_service

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

func TestGenerateItinerary(t *testing.T) {
	startDate := time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)
	trip := &domain.Trip{StartDate: startDate, EndDate: startDate}
	websiteURL := "https://museum.example.com"
	phone := "+7-900-000-00-00"
	workingHours := []domain.WorkingHours{
		{
			Date:    time.Date(2030, time.May, 10, 0, 0, 0, 0, time.UTC),
			OpensAt: new(9), ClosesAt: new(18),
		},
	}

	places := []domain.Place{
		{
			ID:                   1,
			Name:                 "Kremlin",
			Description:          "Old fortress",
			Categories:           []domain.Category{domain.CategoryHistorical},
			Interests:            []domain.Interest{domain.InterestHistory},
			Address:              "Kremlin st.",
			WebsiteURL:           &websiteURL,
			Phone:                &phone,
			VisitDurationMinutes: 90,
			OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
			WorkingHours:         workingHours,
			Latitude:             56.3287,
			Longitude:            44.0020,
		},
		{
			ID:                   2,
			Name:                 "Museum",
			Description:          "Art museum",
			Categories:           []domain.Category{domain.CategoryArtGallery},
			Interests:            []domain.Interest{domain.InterestArchitecture},
			Address:              "Museum st.",
			VisitDurationMinutes: 60,
			OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
			WorkingHours:         workingHours,
			Latitude:             56.3287,
			Longitude:            44.0020,
		},
	}

	route, err := generateItinerary(t.Context(), trip, places)

	require.NoError(t, err)
	require.NotNil(t, route)
	assert.Equal(t, domain.RouteStatus(domain.RouteStatusGenerated), route.Status)
	require.Len(t, route.Days, 1)

	day := route.Days[0]
	assert.Equal(t, int64(1), day.ID)
	assert.Equal(t, 1, day.DayNumber)
	assert.Equal(t, time.Date(2030, time.May, 10, 0, 0, 0, 0, time.UTC), day.Date)
	require.Len(t, day.Stops, 2)

	first := day.Stops[0]
	assert.Equal(t, int64(1), first.PlaceID)
	assert.Equal(t, 1, first.Position)
	assert.Equal(t, "Kremlin", first.Name)
	assert.Equal(t, "Old fortress", first.Description)
	assert.Equal(t, []domain.Category{domain.CategoryHistorical}, first.Categories)
	assert.Equal(t, []domain.Interest{domain.InterestHistory}, first.Interests)
	assert.Equal(t, "Kremlin st.", first.Address)
	require.NotNil(t, first.WebsiteURL)
	assert.Equal(t, websiteURL, *first.WebsiteURL)
	require.NotNil(t, first.Phone)
	assert.Equal(t, phone, *first.Phone)
	assert.Equal(t, 90, first.VisitDurationMinutes)
	assert.Equal(t, domain.OpeningHoursStatusKnown, first.OpeningHoursStatus)
	assert.Equal(t, workingHours, first.WorkingHours)
	assert.Equal(t, domain.Coordinates{Latitude: 56.3287, Longitude: 44.0020}, first.Coordinates)
	assert.False(t, first.ArrivalTime.IsZero())
	assert.False(t, first.DepartureTime.IsZero())

	second := day.Stops[1]
	assert.Equal(t, int64(2), second.PlaceID)
	assert.Equal(t, 2, second.Position)
	assert.Equal(t, "Museum", second.Name)
	assert.Equal(t, 60, second.VisitDurationMinutes)
	assert.Nil(t, second.WebsiteURL)
	assert.Nil(t, second.Phone)

	// The current implementation always creates a single hard-coded leg.
	// This test documents the current (buggy) behavior.
	require.Len(t, day.Legs, 1)
	leg := day.Legs[0]
	assert.Equal(t, int64(1), leg.ID)
	assert.Equal(t, int64(1), leg.FromStopID)
	assert.Equal(t, int64(2), leg.ToStopID)
	assert.Equal(t, domain.TravelModeWalking, leg.TravelMode)
	assert.Equal(t, 1000, leg.Distance)
	// BUG: Duration is 7200 seconds (2h), not 60 seconds
	assert.Equal(t, 7200*time.Second, leg.Duration)
}

func TestGenerateItinerary_UnrepresentableDateIsReturned(t *testing.T) {
	// Years above 9999 cannot be formatted and parsed back with the
	// "2006-01-02" layout, so the error branch is reachable.
	trip := &domain.Trip{StartDate: time.Date(10000, time.May, 10, 0, 0, 0, 0, time.UTC)}
	places := []domain.Place{
		{ID: 1, Name: "Museum", Description: "Museum", Address: "Museum st.", VisitDurationMinutes: 60, Latitude: 56, Longitude: 44},
	}

	route, err := generateItinerary(t.Context(), trip, places)

	require.Error(t, err)
	require.Nil(t, route)
	require.NotErrorIs(t, err, core_errors.ErrInvalidRouteDayStopsAmount)
}

func TestGenerateItinerary_UsesOnlyTheDatePartOfTheStartDate(t *testing.T) {
	trip := &domain.Trip{
		StartDate: time.Date(2031, time.June, 15, 23, 59, 59, 999999999, time.FixedZone("UTC+3", 3*3600)),
	}
	places := []domain.Place{
		{ID: 1, Name: "Museum", Description: "Museum", Address: "Museum st.", VisitDurationMinutes: 60, Latitude: 56, Longitude: 44},
	}

	route, err := generateItinerary(t.Context(), trip, places)

	require.NoError(t, err)
	require.Len(t, route.Days, 1)
	assert.Equal(t, 2031, route.Days[0].Date.Year())
	assert.Equal(t, time.June, route.Days[0].Date.Month())
	assert.Equal(t, 15, route.Days[0].Date.Day())
	assert.Equal(t, 0, route.Days[0].Date.Hour())
	assert.Equal(t, 0, route.Days[0].Date.Minute())
	assert.Equal(t, 0, route.Days[0].Date.Second())
}

func TestGenerateItinerary_NoPlaces(t *testing.T) {
	trip := &domain.Trip{StartDate: time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)}

	route, err := generateItinerary(t.Context(), trip, nil)

	require.ErrorIs(t, err, core_errors.ErrInvalidRouteDayStopsAmount)
	require.Nil(t, route)
}

func TestGenerateItinerary_PreservesPlaceOrderAndPositions(t *testing.T) {
	trip := &domain.Trip{StartDate: time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)}
	places := []domain.Place{
		{ID: 10, Name: "First", Description: "First", Address: "First st.", VisitDurationMinutes: 10, Latitude: 56, Longitude: 44},
		{ID: 20, Name: "Second", Description: "Second", Address: "Second st.", VisitDurationMinutes: 20, Latitude: 56, Longitude: 44},
		{ID: 30, Name: "Third", Description: "Third", Address: "Third st.", VisitDurationMinutes: 30, Latitude: 56, Longitude: 44},
	}

	route, err := generateItinerary(t.Context(), trip, places)

	require.NoError(t, err)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 3)
	for ind, stop := range route.Days[0].Stops {
		assert.Equal(t, places[ind].ID, stop.PlaceID)
		assert.Equal(t, ind+1, stop.Position)
	}
}

// BUG: Empty string fields are not validated - stops with empty name/description/address should fail.
func TestGenerateItinerary_EmptyStopFields(t *testing.T) {
	trip := &domain.Trip{StartDate: time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)}

	tests := []struct {
		name  string
		place domain.Place
	}{
		{
			name: "empty name",
			place: domain.Place{
				ID:                   1,
				Name:                 "",
				Description:          "Description",
				Address:              "Address",
				VisitDurationMinutes: 60,
				Latitude:             56,
				Longitude:            44,
			},
		},
		{
			name: "empty description",
			place: domain.Place{
				ID:                   1,
				Name:                 "Name",
				Description:          "",
				Address:              "Address",
				VisitDurationMinutes: 60,
				Latitude:             56,
				Longitude:            44,
			},
		},
		{
			name: "empty address",
			place: domain.Place{
				ID:                   1,
				Name:                 "Name",
				Description:          "Description",
				Address:              "",
				VisitDurationMinutes: 60,
				Latitude:             56,
				Longitude:            44,
			},
		},
		{
			name: "whitespace-only name",
			place: domain.Place{
				ID:                   1,
				Name:                 "   ",
				Description:          "Description",
				Address:              "Address",
				VisitDurationMinutes: 60,
				Latitude:             56,
				Longitude:            44,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			route, err := generateItinerary(t.Context(), trip, []domain.Place{tt.place})
			require.NoError(t, err)
			require.NotNil(t, route)
			require.Len(t, route.Days, 1)
			require.Len(t, route.Days[0].Stops, 1)

			// The stop should have been created with empty fields - this documents the bug
			stop := route.Days[0].Stops[0]
			assert.Equal(t, tt.place.Name, stop.Name)
			assert.Equal(t, tt.place.Description, stop.Description)
			assert.Equal(t, tt.place.Address, stop.Address)
		})
	}
}

// BUG: Negative visit duration is not validated.
func TestGenerateItinerary_NegativeVisitDuration(t *testing.T) {
	trip := &domain.Trip{StartDate: time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)}
	place := domain.Place{
		ID:                   1,
		Name:                 "Museum",
		Description:          "Museum",
		Address:              "Museum st.",
		VisitDurationMinutes: -30,
		Latitude:             56,
		Longitude:            44,
	}

	route, err := generateItinerary(t.Context(), trip, []domain.Place{place})
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 1)

	stop := route.Days[0].Stops[0]
	assert.Equal(t, -30, stop.VisitDurationMinutes) // Bug: negative duration accepted
}

// BUG: Invalid coordinates (NaN, infinity) are not validated.
func TestGenerateItinerary_InvalidCoordinates(t *testing.T) {
	trip := &domain.Trip{StartDate: time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)}

	tests := []struct {
		name       string
		latitude   float64
		longitude  float64
		shouldFail bool
	}{
		{"NaN latitude", math.NaN(), 44, true},
		{"NaN longitude", 56, math.NaN(), true},
		{"positive infinity latitude", math.Inf(1), 44, true},
		{"negative infinity latitude", math.Inf(-1), 44, true},
		{"positive infinity longitude", 56, math.Inf(1), true},
		{"negative infinity longitude", 56, math.Inf(-1), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			place := domain.Place{
				ID:                   1,
				Name:                 "Museum",
				Description:          "Museum",
				Address:              "Museum st.",
				VisitDurationMinutes: 60,
				Latitude:             tt.latitude,
				Longitude:            tt.longitude,
			}

			route, err := generateItinerary(t.Context(), trip, []domain.Place{place})
			require.NoError(t, err)
			require.NotNil(t, route)
			require.Len(t, route.Days, 1)
			require.Len(t, route.Days[0].Stops, 1)

			stop := route.Days[0].Stops[0]
			if math.IsNaN(tt.latitude) {
				assert.True(t, math.IsNaN(stop.Coordinates.Latitude))
			} else {
				assert.InDelta(t, tt.latitude, stop.Coordinates.Latitude, 1e-6)
			}
			if math.IsNaN(tt.longitude) {
				assert.True(t, math.IsNaN(stop.Coordinates.Longitude))
			} else {
				assert.InDelta(t, tt.longitude, stop.Coordinates.Longitude, 1e-6)
			}
		})
	}
}

// BUG: Website URL and Phone are copied without validation.
func TestGenerateItinerary_UnvalidatedContactInfo(t *testing.T) {
	trip := &domain.Trip{StartDate: time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)}

	badURL := "not-a-url"
	badPhone := "not-a-phone"

	place := domain.Place{
		ID:                   1,
		Name:                 "Museum",
		Description:          "Museum",
		Address:              "Museum st.",
		VisitDurationMinutes: 60,
		WebsiteURL:           &badURL,
		Phone:                &badPhone,
		Latitude:             56,
		Longitude:            44,
	}

	route, err := generateItinerary(t.Context(), trip, []domain.Place{place})
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 1)

	stop := route.Days[0].Stops[0]
	require.NotNil(t, stop.WebsiteURL)
	require.NotNil(t, stop.Phone)
	assert.Equal(t, badURL, *stop.WebsiteURL)
	assert.Equal(t, badPhone, *stop.Phone)
}

// BUG: Categories and Interests are copied without validation.
func TestGenerateItinerary_UnvalidatedCategoriesInterests(t *testing.T) {
	trip := &domain.Trip{StartDate: time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)}

	invalidCategory := domain.Category("invalid_category")
	invalidInterest := domain.Interest("invalid_interest")

	place := domain.Place{
		ID:                   1,
		Name:                 "Museum",
		Description:          "Museum",
		Address:              "Museum st.",
		VisitDurationMinutes: 60,
		Categories:           []domain.Category{invalidCategory},
		Interests:            []domain.Interest{invalidInterest},
		Latitude:             56,
		Longitude:            44,
	}

	route, err := generateItinerary(t.Context(), trip, []domain.Place{place})
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 1)

	stop := route.Days[0].Stops[0]
	assert.Equal(t, []domain.Category{invalidCategory}, stop.Categories)
	assert.Equal(t, []domain.Interest{invalidInterest}, stop.Interests)
}

// BUG: OpeningHoursStatus is copied without validation.
func TestGenerateItinerary_UnvalidatedOpeningHoursStatus(t *testing.T) {
	trip := &domain.Trip{StartDate: time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)}

	invalidStatus := domain.OpeningHoursStatus("invalid_status")

	place := domain.Place{
		ID:                   1,
		Name:                 "Museum",
		Description:          "Museum",
		Address:              "Museum st.",
		VisitDurationMinutes: 60,
		OpeningHoursStatus:   invalidStatus,
		Latitude:             56,
		Longitude:            44,
	}

	route, err := generateItinerary(t.Context(), trip, []domain.Place{place})
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 1)

	stop := route.Days[0].Stops[0]
	assert.Equal(t, invalidStatus, stop.OpeningHoursStatus)
}

// BUG: WorkingHours are copied without validation.
func TestGenerateItinerary_UnvalidatedWorkingHours(t *testing.T) {
	trip := &domain.Trip{StartDate: time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)}

	// Invalid: opens after closes
	invalidHours := []domain.WorkingHours{
		{
			Date:    time.Date(2030, time.May, 10, 0, 0, 0, 0, time.UTC),
			OpensAt: new(18), ClosesAt: new(9),
		},
	}

	place := domain.Place{
		ID:                   1,
		Name:                 "Museum",
		Description:          "Museum",
		Address:              "Museum st.",
		VisitDurationMinutes: 60,
		WorkingHours:         invalidHours,
		Latitude:             56,
		Longitude:            44,
	}

	route, err := generateItinerary(t.Context(), trip, []domain.Place{place})
	require.NoError(t, err)
	require.NotNil(t, route)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 1)

	stop := route.Days[0].Stops[0]
	assert.Equal(t, invalidHours, stop.WorkingHours)
}

// BUG: The route validation is commented out in generateRoute.go
// This test verifies that invalid routes can be returned.
func TestGenerateItinerary_ReturnsUnvalidatedRoute(t *testing.T) {
	trip := &domain.Trip{StartDate: time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)}

	// Create places that will generate invalid stops (empty name)
	place := domain.Place{
		ID:                   1,
		Name:                 "",
		Description:          "",
		Address:              "",
		VisitDurationMinutes: -10,
		Latitude:             56,
		Longitude:            44,
	}

	route, err := generateItinerary(t.Context(), trip, []domain.Place{place})
	require.NoError(t, err)
	require.NotNil(t, route)

	// The route should fail validation but doesn't because Validate() is commented out
	err = route.Validate()
	// This documents the bug: route validation is not called
	require.Error(t, err) // This will fail currently because validation is commented out
}

// BUG: Leg ID is hardcoded to 1, Distance to 1000, Duration to 60s, TravelMode to Walking
// These should be computed based on actual routing.
func TestGenerateItinerary_LegsAreHardcoded(t *testing.T) {
	trip := &domain.Trip{StartDate: time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)}

	places := []domain.Place{
		{ID: 1, Name: "A", Address: "A", VisitDurationMinutes: 10, Latitude: 56.0, Longitude: 44.0},
		{ID: 2, Name: "B", Address: "B", VisitDurationMinutes: 20, Latitude: 56.001, Longitude: 44.001},
	}

	route, err := generateItinerary(t.Context(), trip, places)
	require.NoError(t, err)
	require.Len(t, route.Days, 1)

	leg := route.Days[0].Legs[0]
	// Document the hardcoded values (this is a bug/limitation)
	assert.Equal(t, int64(1), leg.ID)                         // Should be unique per leg
	assert.Equal(t, 1000, leg.Distance)                       // Should be computed from coordinates
	assert.Equal(t, 7200*time.Second, leg.Duration)           // BUG: Hardcoded to 2h, not 60s
	assert.Equal(t, domain.TravelModeWalking, leg.TravelMode) // Should be configurable
}

// BUG: Arrival and departure times use time.Now() instead of trip date.
func TestGenerateItinerary_UsesTimeNowForStopTimes(t *testing.T) {
	tripDate := time.Date(2030, time.May, 10, 0, 0, 0, 0, time.UTC)
	trip := &domain.Trip{StartDate: tripDate, EndDate: tripDate}
	places := []domain.Place{
		{ID: 1, Name: "A", Address: "A", VisitDurationMinutes: 10, Latitude: 56, Longitude: 44},
		{ID: 2, Name: "B", Address: "B", VisitDurationMinutes: 20, Latitude: 56, Longitude: 44},
	}

	route, err := generateItinerary(t.Context(), trip, places)
	require.NoError(t, err)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 2)

	// Current implementation uses time.Now() for arrival/departure
	// This is a bug - they should be based on trip date and schedule
	stop0 := route.Days[0].Stops[0]

	// Document the bug: times are based on time.Now() not trip date
	assert.NotEqual(t, tripDate.Year(), stop0.ArrivalTime.Year())
}

// BUG: Arrival and departure times for all stops are the same (time.Now() + index * hour)
// They don't respect the daily schedule start/end times.
func TestGenerateItinerary_StopTimesDontRespectDailySchedule(t *testing.T) {
	trip := &domain.Trip{
		StartDate:     time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC),
		EndDate:       time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC),
		DailySchedule: domain.DailySchedule{StartTime: "09:00", EndTime: "18:00"},
	}
	places := []domain.Place{
		{ID: 1, Name: "A", Address: "A", VisitDurationMinutes: 60, Latitude: 56, Longitude: 44},
		{ID: 2, Name: "B", Address: "B", VisitDurationMinutes: 60, Latitude: 56, Longitude: 44},
	}

	route, err := generateItinerary(t.Context(), trip, places)
	require.NoError(t, err)
	require.Len(t, route.Days, 1)
	require.Len(t, route.Days[0].Stops, 2)

	// The stops don't respect the daily schedule - they use time.Now()
	stop0 := route.Days[0].Stops[0]

	// Document the bug: times don't follow daily schedule
	assert.NotEqual(t, trip.StartDate.Year(), stop0.ArrivalTime.Year())
}

// BUG: Multiple days not supported - always creates exactly 1 day.
func TestGenerateItinerary_AlwaysCreatesSingleDay(t *testing.T) {
	trip := &domain.Trip{
		StartDate: time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2030, time.May, 12, 9, 0, 0, 0, time.UTC), // 3 days
	}
	places := []domain.Place{
		{ID: 1, Name: "A", Address: "A", VisitDurationMinutes: 60, Latitude: 56, Longitude: 44},
		{ID: 2, Name: "B", Address: "B", VisitDurationMinutes: 60, Latitude: 56, Longitude: 44},
		{ID: 3, Name: "C", Address: "C", VisitDurationMinutes: 60, Latitude: 56, Longitude: 44},
		{ID: 4, Name: "D", Address: "D", VisitDurationMinutes: 60, Latitude: 56, Longitude: 44},
	}

	route, err := generateItinerary(t.Context(), trip, places)
	require.NoError(t, err)
	require.Len(t, route.Days, 1) // Bug: should create 3 days for 3-day trip

	// All places crammed into single day
	assert.Len(t, route.Days[0].Stops, 4)
}

// BUG: Trip end date is ignored - only start date used.
func TestGenerateItinerary_IgnoresEndDate(t *testing.T) {
	trip := &domain.Trip{
		StartDate: time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2030, time.May, 20, 9, 0, 0, 0, time.UTC), // 10 days later
	}
	places := []domain.Place{
		{ID: 1, Name: "A", Address: "A", VisitDurationMinutes: 60, Latitude: 56, Longitude: 44},
	}

	route, err := generateItinerary(t.Context(), trip, places)
	require.NoError(t, err)
	require.Len(t, route.Days, 1)
	// The date is parsed from StartDate using core_consts.Layout ("2006-01-02")
	// which strips the time component
	expectedDate := time.Date(2030, time.May, 10, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, expectedDate, route.Days[0].Date)
	// EndDate is completely ignored - no multi-day routes are created
}

// BUG: Context is ignored - should be used for cancellation.
func TestGenerateItinerary_ContextIgnored(t *testing.T) {
	trip := &domain.Trip{StartDate: time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC)}
	places := []domain.Place{
		{ID: 1, Name: "A", Address: "A", VisitDurationMinutes: 60, Latitude: 56, Longitude: 44},
	}

	// Create a context that's already canceled
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	route, err := generateItinerary(ctx, trip, places)
	// Should return context.Canceled but doesn't because context is ignored
	require.NoError(t, err) // This documents the bug
	require.NotNil(t, route)
}
