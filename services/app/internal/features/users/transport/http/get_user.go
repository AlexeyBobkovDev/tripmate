package users_transport_http

import (
	"errors"
	"net/http"
	"strconv"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	core_logger "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/logger"
	core_http_response "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/http/response"
	core_utils "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/utils"
)

// GetUser handles GET /users/{userID}. It responds 200 with the user, or an
// error status (400, 404, or 500) with an ErrorResponse body.
//
// GetUser godoc
//
//	@Summary		Get User
//	@Description	Gets a user
//	@ID				get-user
//	@Tags			users
//	@Param			userID	path		int									true	"User ID"
//	@Success		200		{object}	UserResponse						"Successfully retrieved user"
//	@Failure		400		{object}	core_http_response.ErrorResponse	"Invalid user ID"
//	@Failure		404		{object}	core_http_response.ErrorResponse	"Not Found"
//	@Failure		500		{object}	core_http_response.ErrorResponse	"Internal Server Error"
//	@Router			/users/{userID} [get]
func (h *UsersHTTPHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(w, logger)

	userID, err := strconv.ParseInt(core_utils.GetPathParam(r, UserIDParam), 10, 64)
	if err != nil {
		responseHandler.ErrorResponse(
			errors.Join(err, core_errors.ErrBadRequest),
			"Bad Request",
		)
		return
	}
	if userID <= 0 {
		responseHandler.ErrorResponse(
			core_errors.ErrBadRequest,
			"userID must be greater than zero",
		)
		return
	}

	response, err := h.usersService.GetUser(
		ctx,
		userID,
	)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get user",
		)
		return
	}

	userDTO := userDTOFromDomain(response)

	responseHandler.JSONResponse(http.StatusOK, userDTO)
}
