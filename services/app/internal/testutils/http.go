package testutils

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	core_logger "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/logger"
)

// SetupHTTP builds a request carrying a test logger in its context and a
// response recorder, so handlers that read the logger via
// core_logger.FromContext can run without a real server.
func SetupHTTP(t *testing.T, method, path string, body io.Reader) (*httptest.ResponseRecorder, *http.Request) {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, path, body)
	logger := SetupLogger(t, TestLevel, t.TempDir())
	ctx := core_logger.ToContext(req.Context(), logger)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	return rec, req
}
