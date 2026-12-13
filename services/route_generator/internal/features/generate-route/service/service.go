package generate_route_service

import (
	"context"

	generate_route_dto "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/dto"
)

// GenerateRouteRepository is the read side of route generation.
//
//go:generate mockgen -source service.go -destination mocks/generate_route_repository.go -package mocks
type GenerateRouteRepository interface {
	// FindCandidates returns the places that may be scheduled for the criteria.
	FindCandidates(
		ctx context.Context,
		criteria FindCandidatesCriteria,
	) ([]generate_route_dto.PlaceRecord, error)
}

// GenerateRouteService orchestrates route generation from repository data.
type GenerateRouteService struct {
	generateRouteRepository GenerateRouteRepository
}

// NewGenerateRouteService returns a service backed by generateRouteRepository.
func NewGenerateRouteService(
	generateRouteRepository GenerateRouteRepository,
) *GenerateRouteService {
	return &GenerateRouteService{
		generateRouteRepository: generateRouteRepository,
	}
}
