package routes_transport_http

import (
	"net/http"

	core_logger "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/logger"
	core_http_response "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/http/response"
)

// GetRoute handles GET /routes/{tripID}/{routeID}. It responds 200 with the
// route, or an error status (400, 404, or 500) with an ErrorResponse body.
//
// GetRoute godoc
//
//	@Summary		Get Route
//	@Description	Gets a route
//	@ID				get-route
//	@Tags			routes
//	@Param			tripID	path		int									true	"Trip ID"
//	@Param			routeID	path		int									true	"Route ID"
//	@Success		200		{object}	RouteResponse						"Successfully retrieved route"
//	@Failure		400		{object}	core_http_response.ErrorResponse	"Invalid trip/route ID"
//	@Failure		404		{object}	core_http_response.ErrorResponse	"Not Found"
//	@Failure		500		{object}	core_http_response.ErrorResponse	"Internal Server Error"
//	@Router			/routes/{tripID}/{routeID} [get]
func (h *RoutesHTTPHandler) GetRoute(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(w, logger)

	tripID, err := parsePositivePathParam(r, TripIDParam)
	if err != nil {
		responseHandler.ErrorResponse(err, "Bad Request")
		return
	}

	routeID, err := parsePositivePathParam(r, RouteIDParam)
	if err != nil {
		responseHandler.ErrorResponse(err, "Bad Request")
		return
	}

	response, err := h.routesService.GetRoute(
		ctx,
		tripID,
		routeID,
	)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get route",
		)
		return
	}

	routeDTO := routeDTOFromDomain(response)

	responseHandler.JSONResponse(http.StatusOK, routeDTO)
}
