package generate_route_service

import (
	"context"

	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
)

//go:generate mockgen -source service.go -destination mocks/generate_route_repository.go -package mocks
type GenerateRouteRepository interface {
	FindCandidates(
		ctx context.Context,
		criterial FindCandidatesCriteria,
	) ([]domain.Place, error)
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
