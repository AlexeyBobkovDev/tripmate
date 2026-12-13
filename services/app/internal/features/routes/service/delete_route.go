package routes_service

import (
	"context"
	"fmt"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// DeleteRoute removes route routeID of tripID. Invalid IDs return an error
// wrapping ErrBadRequest; ErrNotFound is returned when the route does not
// exist.
func (s *RoutesService) DeleteRoute(
	ctx context.Context,
	tripID int64,
	routeID int64,
) error {
	if tripID <= 0 {
		return fmt.Errorf("invalid trip id: must be greater than 0, got %d: %w", tripID, core_errors.ErrBadRequest)
	}
	if routeID <= 0 {
		return fmt.Errorf("invalid route id: must be greater than 0, got %d: %w", routeID, core_errors.ErrBadRequest)
	}
	return s.routesRepository.DeleteRoute(ctx, tripID, routeID)
}
