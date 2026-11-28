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
		return nil, status.Error(codes.InvalidArgument, "invalid trip data")
	}

	criteria := FindCandidatesCriteria{
		CityName:  "Nizhny Novgorod",
		Interests: trip.Interests,
		Date:      trip.StartDate,
	}

	places, err := s.generateRouteRepository.FindCandidates(ctx, criteria)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get places")
	}

	route, err := generateItinerary(ctx, trip, places)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate itinerary")
	}

	// if err := route.Validate(); err != nil {
	// 	return nil, status.Error(codes.Internal, "invalid returned route data")
	// }

	return route, nil
}
