package routes_transport_http

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	core_utils "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/utils"
)

// parsePositivePathParam parses a path parameter as a positive int64. It returns
// an error wrapping ErrBadRequest when the value is not a number or not
// positive.
func parsePositivePathParam(r *http.Request, param string) (int64, error) {
	id, err := strconv.ParseInt(core_utils.GetPathParam(r, param), 10, 64)
	if err != nil {
		return 0, errors.Join(err, core_errors.ErrBadRequest)
	}
	if id <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero: %w", param, core_errors.ErrBadRequest)
	}

	return id, nil
}
