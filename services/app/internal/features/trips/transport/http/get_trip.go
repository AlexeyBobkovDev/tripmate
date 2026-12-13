package trips_transport_http

import (
	"errors"
	"net/http"
	"strconv"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	core_logger "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/logger"
	core_http_response "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/http/response"
	core_utils "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/utils"
)

// GetTrip handles GET /trips/{ownerID}/{tripID}. It responds 200 with the trip,
// or an error status (400, 404, or 500) with an ErrorResponse body.
//
// GetTrip godoc
//
//	@Summary		Get Trip
//	@Description	Gets a trip
//	@ID				get-trip
//	@Tags			trips
//	@Param			ownerID	path		int									true	"OwnerID ID"
//	@Param			tripID	path		int									true	"Trip ID"
//	@Success		200		{object}	TripResponse						"Successfully retrieved trip"
//	@Failure		400		{object}	core_http_response.ErrorResponse	"Invalid trip ID"
//	@Failure		404		{object}	core_http_response.ErrorResponse	"Not Found"
//	@Failure		500		{object}	core_http_response.ErrorResponse	"Internal Server Error"
//	@Router			/trips/{ownerID}/{tripID} [get]
func (h *TripsHTTPHandler) GetTrip(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(w, logger)

	ownerID, err := strconv.ParseInt(core_utils.GetPathParam(r, OwnerIDParam), 10, 64)
	if err != nil {
		responseHandler.ErrorResponse(
			errors.Join(err, core_errors.ErrBadRequest),
			"Bad Request",
		)
		return
	}
	if ownerID <= 0 {
		responseHandler.ErrorResponse(
			core_errors.ErrBadRequest,
			"ownerID must be greater than zero",
		)
		return
	}

	tripID, err := strconv.ParseInt(core_utils.GetPathParam(r, TripIDParam), 10, 64)
	if err != nil {
		responseHandler.ErrorResponse(
			errors.Join(err, core_errors.ErrBadRequest),
			"Bad Request",
		)
		return
	}
	if tripID <= 0 {
		responseHandler.ErrorResponse(
			core_errors.ErrBadRequest,
			"tripID must be greater than zero",
		)
		return
	}

	response, err := h.tripsService.GetTrip(
		ctx,
		ownerID,
		tripID,
	)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get trip",
		)
		return
	}

	tripDTO := tripDTOFromDomain(response)

	responseHandler.JSONResponse(http.StatusOK, tripDTO)
}
