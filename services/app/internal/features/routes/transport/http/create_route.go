package routes_transport_http

import (
	"net/http"

	core_logger "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/logger"
	core_http_response "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/http/response"
)

// CreateRoute handles POST /routes/{ownerID}/{tripID}. It responds 201 with the
// created route, or an error status (400, 409, or 500) with an ErrorResponse
// body.
//
// CreateRoute godoc
//
//	@Summary		Create Route
//	@Description	Creates a new route
//	@ID				create-route
//	@Tags			routes
//	@Accept			json
//	@Produce		json
//	@Param			ownerID	path		int									true	"Owner ID"
//	@Param			tripID	path		int									true	"Trip ID"
//	@Success		201		{object}	RouteResponse						"Created route"
//	@Failure		400		{object}	core_http_response.ErrorResponse	"Invalid owner/trip ID"
//	@Failure		409		{object}	core_http_response.ErrorResponse	"Conflict"
//	@Failure		500		{object}	core_http_response.ErrorResponse	"Internal Server Error"
//	@Router			/routes/{ownerID}/{tripID} [post]
func (h *RoutesHTTPHandler) CreateRoute(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(rw, logger)

	ownerID, err := parsePositivePathParam(r, OwnerIDParam)
	if err != nil {
		responseHandler.ErrorResponse(err, "Bad Request")
		return
	}

	tripID, err := parsePositivePathParam(r, TripIDParam)
	if err != nil {
		responseHandler.ErrorResponse(err, "Bad Request")
		return
	}

	response, err := h.routesService.CreateRoute(ctx, ownerID, tripID)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to create route",
		)
		return
	}

	routeResponse := routeDTOFromDomain(response)
	responseHandler.JSONResponse(
		http.StatusCreated,
		routeResponse,
	)
}
