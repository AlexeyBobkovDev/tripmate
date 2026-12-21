package generate_route_service

import (
	"context"
	"fmt"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
)

// GenerateRoute validates the trip, loads candidate places for its interests,
// resolves their working hours and builds the itinerary. The candidate city is
// currently hard-coded to Nizhny Novgorod. Validation, repository and itinerary
// errors are wrapped with context.
func (s *GenerateRouteService) GenerateRoute(
	ctx context.Context,
	trip *domain.Trip,
) (*domain.Route, error) {
	if err := trip.Validate(); err != nil {
		return nil, fmt.Errorf("invalid trip data: %w", err)
	}

	criteria := FindCandidatesCriteria{
		CityName:  "Nizhny Novgorod",
		Interests: trip.Interests,
		Date:      trip.StartDate,
	}

	places, err := s.generateRouteRepository.FindCandidates(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("find candidate places: %w", err)
	}

	organizedPlaces, err := organizePlacesWorkingHours(trip, places)
	if err != nil {
		return nil, fmt.Errorf("organize places working hours: %w", err)
	}

	route, err := generateItinerary(ctx, trip, organizedPlaces)
	if err != nil {
		return nil, fmt.Errorf("generate itinerary: %w", err)
	}

	// if err := route.Validate(); err != nil {
	// 	return nil, status.Error(codes.Internal, "invalid returned route data")
	// }

	return route, nil
}
