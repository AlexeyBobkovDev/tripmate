package generate_route_service

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
)

func (s *GenerateRouteService) GenerateRoute(
	ctx context.Context,
	trip *domain.Trip,
) (*domain.Route, error) {
	if err := trip.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid trip data: %v", err)
	}

	criteria := FindCandidatesCriteria{
		CityName:  "Nizhny Novgorod",
		Interests: trip.Interests,
		Date:      trip.StartDate,
	}

	places, err := s.generateRouteRepository.FindCandidates(ctx, criteria)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "find candidate places: %v", err)
	}

	organizedPlaces, err := organizePlacesWorkingHours(trip, places)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "organize places working hours: %v", err)
	}

	route, err := generateItinerary(ctx, trip, organizedPlaces)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "generate itinerary: %v", err)
	}

	// if err := route.Validate(); err != nil {
	// 	return nil, status.Error(codes.Internal, "invalid returned route data")
	// }

	return route, nil
}
