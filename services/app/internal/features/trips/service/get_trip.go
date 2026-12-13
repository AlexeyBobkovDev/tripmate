package trips_service

import (
	"context"
	"fmt"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// GetTrip returns tripID of ownerID. Invalid IDs return an error wrapping
// ErrBadRequest; ErrNotFound is returned when the trip does not exist.
func (s *TripsService) GetTrip(
	ctx context.Context,
	ownerID int64,
	tripID int64,
) (*domain.Trip, error) {
	if ownerID <= 0 {
		return nil, fmt.Errorf("invalid owner id: must be greater than 0, got %d: %w", ownerID, core_errors.ErrBadRequest)
	}
	if tripID <= 0 {
		return nil, fmt.Errorf("invalid trip id: must be greater than 0, got %d: %w", tripID, core_errors.ErrBadRequest)
	}
	return s.tripsRepository.GetTrip(ctx, ownerID, tripID)
}
