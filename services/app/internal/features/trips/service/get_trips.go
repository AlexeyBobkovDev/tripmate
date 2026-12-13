package trips_service

import (
	"context"
	"fmt"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// GetTrips returns every active trip of ownerID. An invalid owner ID returns an
// error wrapping ErrBadRequest.
func (s *TripsService) GetTrips(
	ctx context.Context,
	ownerID int64,
) (*[]domain.Trip, error) {
	if ownerID <= 0 {
		return nil, fmt.Errorf("invalid owner id: must be greater than 0, got %d: %w", ownerID, core_errors.ErrBadRequest)
	}
	return s.tripsRepository.GetTrips(ctx, ownerID)
}
