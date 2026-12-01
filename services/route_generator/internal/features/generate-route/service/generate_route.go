package generate_route_service

import (
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
	"github.com/k0kubun/pp/v3"
)

func (s *GenerateRouteService) GenerateRoute(
	ctx context.Context,
	trip *domain.Trip,
) (*domain.Route, error) {
	pp.Println("GenerateRouteService Start")

	pp.Println("trip.Validate() Start")
	if err := trip.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid trip data")
	}
	pp.Println("trip.Validate() End")

	criteria := FindCandidatesCriteria{
		CityName:  "Nizhny Novgorod",
		Interests: trip.Interests,
		Date:      trip.StartDate,
	}

	pp.Println("FindCandidates Start")
	places, err := s.generateRouteRepository.FindCandidates(ctx, criteria)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Errorf("failed to get places: %w", err).Error())
	}
	pp.Println("FindCandidates End")

	pp.Println(places[0])

	pp.Println("organize working hours Start")
	organizedPlaces, err := organizePlacesWorkingHours(trip, places)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Errorf("failed to organize place's working hours: %w", err).Error())
	}
	pp.Println("organize working hours end")

	// pp.Println(organizedPlaces)

	pp.Println("generate itinerary Start")
	route, err := generateItinerary(ctx, trip, organizedPlaces)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Errorf("failed to generate itinerary: %w", err).Error())
	}
	pp.Println("generate itinerary end")

	// pp.Println(route)

	// if err := route.Validate(); err != nil {
	// 	return nil, status.Error(codes.Internal, "invalid returned route data")
	// }

	pp.Println("generate route SERVICE END")
	return route, nil
}
