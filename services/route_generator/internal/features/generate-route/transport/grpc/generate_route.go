package transport_grpc_generate_route

import (
	"context"

	route_generator_api_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/api/v1"
)

// GenerateRoute converts the request to a domain trip, delegates to the service
// and converts the result to a GenerateRouteResponse. Service errors, including
// validation errors, are returned to the caller unchanged as gRPC status errors.
func (r *GenerateRouteGRPCTransport) GenerateRoute(
	ctx context.Context,
	in *route_generator_api_v1.GenerateRouteRequest,
) (*route_generator_api_v1.GenerateRouteResponse, error) {
	generatedRoute, err := r.generateRouteService.GenerateRoute(ctx, convertTripDTOToDomain(in))
	if err != nil {
		return nil, err
	}

	return convertRouteDomainToDTO(generatedRoute), nil
}
