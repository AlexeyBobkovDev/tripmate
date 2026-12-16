package routes_service

import (
	"context"
	"errors"
	"fmt"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

var (
	errRouteGeneratorNoRoute = errors.New("route generator returned no route")
	errRouteGeneratorDays    = errors.New("route generator must return exactly one day")
)

// CreateRoute generates a route for tripID owned by ownerID and persists it.
// The generator must return exactly one day. Invalid IDs return an error
// wrapping ErrBadRequest; trip, generator, and persistence failures are wrapped
// with context.
func (s *RoutesService) CreateRoute(
	ctx context.Context,
	ownerID int64,
	tripID int64,
) (*domain.Route, error) {
	if ownerID <= 0 {
		return nil, fmt.Errorf("invalid owner id: must be greater than 0, got %d: %w", ownerID, core_errors.ErrBadRequest)
	}
	if tripID <= 0 {
		return nil, fmt.Errorf("invalid trip id: must be greater than 0, got %d: %w", tripID, core_errors.ErrBadRequest)
	}

	trip, err := s.tripsService.GetTrip(ctx, ownerID, tripID)
	if err != nil {
		return nil, fmt.Errorf("get trip %d for owner %d: %w", tripID, ownerID, err)
	}

	request, err := tripDomainToDTO(trip)
	if err != nil {
		return nil, fmt.Errorf("convert trip %d to DTO: %w", tripID, err)
	}
	generatedRoute, err := s.generateRouteClient.GenerateRoute(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("generate route for trip %d: %w", tripID, err)
	}
	if generatedRoute == nil {
		return nil, fmt.Errorf("generate route for trip %d: %w", tripID, errRouteGeneratorNoRoute)
	}

	days := len(generatedRoute.Days)
	if days != 1 {
		return nil, fmt.Errorf("generate route for trip %d: expected exactly 1 day, got %d: %w", tripID, days, errRouteGeneratorDays)
	}

	convertedRoute, err := routeDomainFromDTO(generatedRoute)
	if err != nil {
		return nil, fmt.Errorf("convert generated route for trip %d: %w", tripID, err)
	}

	// if err := convertedRoute.Validate(); err != nil {
	// 	return nil, fmt.Errorf("validate generatedRoute: %w", err)
	// }

	routeResponse, err := s.routesRepository.CreateRoute(ctx, ownerID, trip, convertedRoute)
	if err != nil {
		return nil, fmt.Errorf("create route for trip %d: %w", tripID, err)
	}
	return routeResponse, nil
}
