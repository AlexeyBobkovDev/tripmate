package trips_service

import (
	"context"
	"errors"
	"fmt"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// PatchTrip applies tripPatch to tripID of ownerID. It returns ErrConflict when
// the patch targets a stale version and an error wrapping ErrBadRequest when
// the patch is invalid; invalid IDs also wrap ErrBadRequest.
func (s *TripsService) PatchTrip(
	ctx context.Context,
	ownerID int64,
	tripID int64,
	tripPatch *domain.TripPatch,
) (*domain.Trip, error) {
	if ownerID <= 0 {
		return nil, fmt.Errorf("invalid owner id: must be greater than 0, got %d: %w", ownerID, core_errors.ErrBadRequest)
	}
	if tripID <= 0 {
		return nil, fmt.Errorf("invalid trip id: must be greater than 0, got %d: %w", tripID, core_errors.ErrBadRequest)
	}

	trip, err := s.tripsRepository.GetTrip(ctx, ownerID, tripID)
	if err != nil {
		return nil, fmt.Errorf("get trip %d for owner %d: %w", tripID, ownerID, err)
	}
	if trip.Version != tripPatch.Version {
		return nil, fmt.Errorf(
			"patch trip %d: expected version %d, current version %d: %w",
			tripID,
			tripPatch.Version,
			trip.Version,
			core_errors.ErrConflict,
		)
	}
	if err = trip.ApplyPatch(tripPatch); err != nil {
		return nil, fmt.Errorf("apply trip patch: %w", errors.Join(err, core_errors.ErrBadRequest))
	}

	trip, err = s.tripsRepository.PatchTrip(ctx, ownerID, tripID, trip)
	if err != nil {
		return nil, fmt.Errorf("patch trip: %w", err)
	}

	return trip, nil
}
