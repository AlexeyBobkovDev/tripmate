package routes_service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// A trip must always have at least one interest because the route generator
// request requires it (generation_request.proto: repeated.min_items = 1).
// PATCH rejects clearing interests, and the converter also fails fast with
// ErrBadRequest instead of producing an invalid request that the gRPC client
// would reject with InvalidArgument (HTTP 500).
func TestTripDomainToDTO_EmptyInterestsIsRejected(t *testing.T) {
	startDate := time.Now().Add(24 * time.Hour)

	trip := domain.NewTrip(
		1,
		1,
		1,
		"Trip to Moscow",
		"Moscow",
		domain.Coordinates{Latitude: 55.7539, Longitude: 37.6208},
		startDate,
		startDate,
		domain.DailySchedule{StartTime: "09:00", EndTime: "18:00"},
		nil,
		domain.Money{AmountMinorUnits: 1500000, Currency: "RUB"},
		[]domain.Interest{},
		"Europe/Moscow",
		time.Time{},
		time.Time{},
		nil,
	)

	dto, err := tripDomainToDTO(trip)
	require.ErrorIs(t, err, core_errors.ErrBadRequest)
	require.Nil(t, dto)
}
