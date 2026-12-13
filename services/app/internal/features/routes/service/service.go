package routes_service

import (
	"context"

	route_generator_api_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/api/v1"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	trips_service "github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/trips/service"
)

// RoutesRepository is the persistence port used by RoutesService.
//
//go:generate mockgen -source=service.go -destination=mocks/route_repository.go -package mocks
type RoutesRepository interface {
	CreateRoute(
		ctx context.Context,
		ownerID int64,
		trip *domain.Trip,
		generatedRoute *domain.RouteCreate,
	) (*domain.Route, error)
	GetRoute(
		ctx context.Context,
		tripID int64,
		routeID int64,
	) (*domain.Route, error)
	GetRoutes(
		ctx context.Context,
		tripID int64,
	) ([]*domain.Route, error)
	DeleteRoute(
		ctx context.Context,
		tripID int64,
		routeID int64,
	) error
	// PatchRoute(
	// 	ctx context.Context,
	// 	ownerID int64,
	// 	routeID int64,
	// 	route *domain.Route,
	// ) (*domain.Route, error)
}

// RoutesService coordinates route generation, persistence, and retrieval.
type RoutesService struct {
	routesRepository    RoutesRepository
	tripsService        *trips_service.TripsService
	generateRouteClient route_generator_api_v1.RouteGeneratorServiceClient
}

// NewRoutesService returns a service that stores routes with routesRepository,
// loads trips through tripsService, and generates routes with
// generateRouteClient.
func NewRoutesService(
	routesRepository RoutesRepository,
	tripsService *trips_service.TripsService,
	generateRouteClient route_generator_api_v1.RouteGeneratorServiceClient,
) *RoutesService {
	return &RoutesService{
		routesRepository:    routesRepository,
		tripsService:        tripsService,
		generateRouteClient: generateRouteClient,
	}
}
