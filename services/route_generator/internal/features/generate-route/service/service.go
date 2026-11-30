package generate_route_service

import (
	"context"

	generate_route_dto "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/features/generate-route/dto"
)

//go:generate mockgen -source service.go -destination mocks/generate_route_repository.go -package mocks
type GenerateRouteRepository interface {
	FindCandidates(
		ctx context.Context,
		criterial FindCandidatesCriteria,
	) ([]generate_route_dto.PlaceRecord, error)
}
type GenerateRouteService struct {
	generateRouteRepository GenerateRouteRepository
}

func NewGenerateRouteService(
	generateRouteRepository GenerateRouteRepository,
) *GenerateRouteService {
	return &GenerateRouteService{
		generateRouteRepository: generateRouteRepository,
	}
}
