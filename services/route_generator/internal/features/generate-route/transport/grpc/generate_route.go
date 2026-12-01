package transport_grpc_generate_route

import (
	"context"

	"google.golang.org/grpc/status"

	route_generator_api_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/api/v1"
	"github.com/k0kubun/pp/v3"
)

func (r *GenerateRouteGRPCTransport) GenerateRoute(
	ctx context.Context,
	in *route_generator_api_v1.GenerateRouteRequest,
) (*route_generator_api_v1.GenerateRouteResponse, error) {
	pp.Println("GenerateRouteTransport Start")
	generatedRoute, err := r.generateRouteService.GenerateRoute(ctx, convertTripDTOToDomain(in))
	if err != nil {
		return nil, status.Error(status.Code(err), err.Error())
	}
	pp.Println("GenerateRouteTransport End")

	return convertRouteDomainToDTO(generatedRoute), nil
}
