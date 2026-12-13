package routes_service

import (
	"context"
	"fmt"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// GetRoutes returns every route of tripID. An invalid trip ID returns an error
// wrapping ErrBadRequest.
func (s *RoutesService) GetRoutes(
	ctx context.Context,
	tripID int64,
) ([]*domain.Route, error) {
	if tripID <= 0 {
		return nil, fmt.Errorf("invalid trip id: must be greater than 0, got %d: %w", tripID, core_errors.ErrBadRequest)
	}
	return s.routesRepository.GetRoutes(ctx, tripID)
}
