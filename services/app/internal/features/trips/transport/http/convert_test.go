package trips_transport_http

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
)

// TestTripDTOFromDomain_MealDurationConversionDoesNotMutateSource verifies
// that tripDTOFromDomain does not mutate the domain trip: the meal duration is
// copied into the response instead of being divided in place, so converting the
// same trip twice must be idempotent and must not change the domain object.
func TestTripDTOFromDomain_MealDurationConversionDoesNotMutateSource(t *testing.T) {
	trip := testTripResponse()
	trip.MealRequirements = []domain.MealRequirement{
		{
			Type:     domain.MealBreakfast,
			Window:   domain.TimeWindow{Start: "08:00", End: "10:00"},
			Duration: 90 * time.Minute,
			Budget:   domain.Money{AmountMinorUnits: 50000, Currency: "RUB"},
		},
	}

	originalDuration := trip.MealRequirements[0].Duration

	first := tripDTOFromDomain(&trip)
	second := tripDTOFromDomain(&trip)

	require.Len(t, first.MealRequirements, 1)
	require.Len(t, second.MealRequirements, 1)

	// The duration should be preserved (90 minutes = 1 hour 30 minutes)
	expectedDuration := 90 * time.Minute
	assert.Equal(t, expectedDuration, first.MealRequirements[0].Duration)
	assert.Equal(t, expectedDuration, second.MealRequirements[0].Duration)
	assert.Equal(t, originalDuration, trip.MealRequirements[0].Duration)
}

// The request DTO accepts duration_minutes in minutes, and the domain stores
// the same value as a time.Duration. When a trip is returned to the client the
// field keeps its duration_minutes name, so it must be encoded in minutes too;
// encoding the raw time.Duration writes nanoseconds.
func TestTripResponse_MealDurationIsEncodedInMinutes(t *testing.T) {
	trip := testTripResponse()
	trip.MealRequirements = []domain.MealRequirement{
		{
			Type:     domain.MealBreakfast,
			Window:   domain.TimeWindow{Start: "08:00", End: "10:00"},
			Duration: 90 * time.Minute,
			Budget:   domain.Money{AmountMinorUnits: 50000, Currency: "RUB"},
		},
	}

	raw, err := json.Marshal(tripDTOFromDomain(&trip))
	require.NoError(t, err)

	var body struct {
		MealRequirements []struct {
			DurationMinutes int64 `json:"duration_minutes"`
		} `json:"meal_requirements"`
	}
	require.NoError(t, json.Unmarshal(raw, &body))
	require.Len(t, body.MealRequirements, 1)
	assert.Equal(t, int64(90), body.MealRequirements[0].DurationMinutes)
}

func TestTripDTOFromDomain_MapsTripFields(t *testing.T) {
	trip := testTripResponse()

	response := tripDTOFromDomain(&trip)

	assert.Equal(t, trip.ID, response.ID)
	assert.Equal(t, trip.OwnerID, response.OwnerID)
	assert.Equal(t, trip.Version, response.Version)
	assert.Equal(t, trip.Name, response.Name)
	assert.Equal(t, trip.PlanningArea, response.PlanningArea)
	assert.Equal(t, trip.StartCoordinates, response.StartCoordinates)
	assert.Equal(t, trip.StartDate, response.StartDate)
	assert.Equal(t, trip.EndDate, response.EndDate)
	assert.Equal(t, trip.DailySchedule, response.DailySchedule)
	assert.Equal(t, trip.Budget, response.Budget)
	assert.Equal(t, trip.Interests, response.Interests)
	assert.Equal(t, trip.TimeZone, response.TimeZone)
	assert.Equal(t, trip.CreatedAt, response.CreatedAt)
	assert.Equal(t, trip.UpdatedAt, response.UpdatedAt)
	assert.Equal(t, trip.DeletedAt, response.DeletedAt)
}

func TestTripDTOsFromDomains_MapsEachTrip(t *testing.T) {
	first := testTripResponse()
	second := testTripResponse()
	second.ID = 2
	second.OwnerID = 2

	trips := []domain.Trip{first, second}

	responses := tripDTOsFromDomains(&trips)

	require.Len(t, responses, 2)
	assert.Equal(t, first.ID, responses[0].ID)
	assert.Equal(t, second.ID, responses[1].ID)
}
