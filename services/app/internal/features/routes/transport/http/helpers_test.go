package routes_transport_http

import (
	"net/http"
	"testing"
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/domain"
	core_logger "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/logger"
	"github.com/AlexeyBobkovDev/tripmate/services/app/internal/testutils"
)

var timeNow = time.Now()

func testRouteResponse() domain.Route {
	return domain.Route{
		ID:          1,
		TripID:      1,
		TripVersion: 1,
		Version:     1,
		Status:      domain.RouteStatusGenerated,
		Days:        []domain.RouteDay{},
		CreatedAt:   timeNow,
		UpdatedAt:   timeNow,
	}
}

func testExpectedRouteResponse() RouteResponse {
	expected := testRouteResponse()
	return RouteResponse{
		ID:          expected.ID,
		TripID:      expected.TripID,
		TripVersion: expected.TripVersion,
		Version:     expected.Version,
		Status:      expected.Status,
		Days:        expected.Days,
		CreatedAt:   expected.CreatedAt,
		UpdatedAt:   expected.UpdatedAt,
	}
}

// withTestLogger attaches the test logger to the request context.
func withTestLogger(t *testing.T, req *http.Request) *http.Request {
	t.Helper()

	logger := testutils.SetupLogger(t, testutils.TestLevel, t.TempDir())
	return req.WithContext(core_logger.ToContext(req.Context(), logger))
}
