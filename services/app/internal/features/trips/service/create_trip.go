package trips_service

import (
	"context"
	"fmt"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// CreateTrip validates trip and stores it for ownerID. An invalid owner ID or
// trip returns an error wrapping ErrBadRequest.
func (s *TripsService) CreateTrip(
	ctx context.Context,
	ownerID int64,
	trip *domain.TripCreate,
) (*domain.Trip, error) {
	if ownerID <= 0 {
		return nil, fmt.Errorf("invalid owner id: must be greater than 0, got %d: %w", ownerID, core_errors.ErrBadRequest)
	}
	if err := trip.Validate(); err != nil {
		return nil, err
	}

	tripResponse, err := s.tripsRepository.CreateTrip(ctx, ownerID, trip)
	if err != nil {
		return nil, fmt.Errorf("create trip for owner %d: %w", ownerID, err)
	}
	return tripResponse, nil
}
