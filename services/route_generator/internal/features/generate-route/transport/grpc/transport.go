package transport_grpc_generate_route

import (
	"context"

	route_generator_api_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/api/v1"
	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/domain"
)

// GenerateRouteService generates a route for a validated trip.
//
//go:generate mockgen -source transport.go -destination mocks/generate_route_service.go -package mocks
type GenerateRouteService interface {
	// GenerateRoute returns a route for trip or an error describing why none
	// could be generated.
	GenerateRoute(
		ctx context.Context,
		trip *domain.Trip,
	) (*domain.Route, error)
}

// GenerateRouteGRPCTransport implements the RouteGenerator gRPC service.
type GenerateRouteGRPCTransport struct {
	route_generator_api_v1.UnimplementedRouteGeneratorServiceServer
	generateRouteService GenerateRouteService
}

// NewGenerateRouteServer returns the gRPC transport backed by
// generateRouteService.
func NewGenerateRouteServer(
	generateRouteService GenerateRouteService,
) *GenerateRouteGRPCTransport {
	return &GenerateRouteGRPCTransport{
		generateRouteService: generateRouteService,
	}
}
