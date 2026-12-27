package core_http_response

import (
	"encoding/json"
	"errors"
	"net/http"

	"go.uber.org/zap"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
	core_logger "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/logger"
)

var errInternalServerError = errors.New("internal server error")

// HTTPResponseHandler writes JSON and error responses to rw, logging them with
// log.
type HTTPResponseHandler struct {
	rw  http.ResponseWriter
	log *core_logger.Logger
}

// NewHTTPResponseHandler returns a response handler that writes to rw and logs
// with log.
func NewHTTPResponseHandler(
	rw http.ResponseWriter,
	log *core_logger.Logger,
) *HTTPResponseHandler {
	return &HTTPResponseHandler{
		rw:  rw,
		log: log,
	}
}

// JSONResponse writes responseBody as JSON with statusCode. Encoding errors are
// logged because the headers have already been sent.
func (h *HTTPResponseHandler) JSONResponse(
	statusCode int,
	responseBody any,
) {
	h.rw.Header().Set("Content-Type", "application/json")
	h.rw.WriteHeader(statusCode)
	if err := json.NewEncoder(h.rw).Encode(responseBody); err != nil {
		h.log.Error("write HTTP response", zap.Error(err))
	}
}

// ErrorResponse maps err to an HTTP status using its sentinel error or
// CodedError category, logs it, and writes an ErrorResponse body containing msg.
// Errors mapped to 5xx (unclassified, CategoryDatabase or unknown categories)
// are reported to the client as a generic 500 so internal details are never
// exposed.
func (h *HTTPResponseHandler) ErrorResponse(err error, msg string) {
	var (
		statusCode int
		logFunc    func(string, ...zap.Field)
	)

	switch {
	case errors.Is(err, core_errors.ErrBadRequest):
		statusCode = http.StatusBadRequest
		logFunc = h.log.Warn
	case errors.Is(err, core_errors.ErrNotFound):
		statusCode = http.StatusNotFound
		logFunc = h.log.Debug
	case errors.Is(err, core_errors.ErrConflict):
		statusCode = http.StatusConflict
		logFunc = h.log.Warn
	default:
		var codedError *core_errors.CodedError
		if !errors.As(err, &codedError) {
			h.log.Error(
				"unclassified application error",
				zap.String("message", msg),
				zap.Error(err),
			)

			h.internalErrorResponse()
			return
		}
		switch codedError.Category {
		case core_errors.CategoryBadRequest:
			statusCode = http.StatusBadRequest
			logFunc = h.log.Warn
		case core_errors.CategoryNotFound:
			statusCode = http.StatusNotFound
			logFunc = h.log.Debug
		case core_errors.CategoryConflict:
			statusCode = http.StatusConflict
			logFunc = h.log.Warn
		default:
			h.log.Error(msg, zap.Error(err))
			h.internalErrorResponse()
			return
		}
	}

	logFunc(msg, zap.Error(err))
	h.errorResponse(statusCode, err, msg)
}

// internalErrorResponse writes a generic 500 body. The real error is logged by
// the caller and never returned to the client.
func (h *HTTPResponseHandler) internalErrorResponse() {
	h.errorResponse(
		http.StatusInternalServerError,
		errInternalServerError,
		"an unexpected error occurred",
	)
}

// NoContent writes a 204 response with no body.
func (h *HTTPResponseHandler) NoContent() {
	h.rw.WriteHeader(http.StatusNoContent)
}

func (h *HTTPResponseHandler) errorResponse(
	statusCode int,
	err error,
	msg string,
) {
	response := ErrorResponse{
		Error:   err.Error(),
		Message: msg,
	}

	h.JSONResponse(
		statusCode,
		response,
	)
}
