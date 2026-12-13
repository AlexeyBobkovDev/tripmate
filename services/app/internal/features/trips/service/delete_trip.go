package trips_service

import (
	"context"
	"fmt"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// DeleteTrip removes tripID of ownerID. Invalid IDs return an error wrapping
// ErrBadRequest; ErrNotFound is returned when the trip does not exist.
func (s *TripsService) DeleteTrip(
	ctx context.Context,
	ownerID int64,
	tripID int64,
) error {
	if ownerID <= 0 {
		return fmt.Errorf("invalid owner id: must be greater than 0, got %d: %w", ownerID, core_errors.ErrBadRequest)
	}
	if tripID <= 0 {
		return fmt.Errorf("invalid trip id: must be greater than 0, got %d: %w", tripID, core_errors.ErrBadRequest)
	}
	return s.tripsRepository.DeleteTrip(ctx, ownerID, tripID)
}
