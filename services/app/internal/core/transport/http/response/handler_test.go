package core_http_response

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	core_logger "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/logger"
	core_postgres_pool_adapters "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/pgx/adapters"
)

func newTestLogger() *core_logger.Logger {
	return &core_logger.Logger{Logger: zap.NewNop()}
}

// A database error is a classified (CategoryDatabase) error, so ErrorResponse
// maps it to 500 but still writes the full error text - including the wrapped
// PostgreSQL error - into the response body. The documented error model says
// internal details are never returned to clients.
func TestErrorResponse_HidesInternalErrors(t *testing.T) {
	recorder := httptest.NewRecorder()
	handler := NewHTTPResponseHandler(recorder, newTestLogger())

	pgErr := &pgconn.PgError{
		Code:           "42P01",
		Message:        `relation "app.users" does not exist`,
		ConstraintName: "users_pkey",
	}
	internalErr := fmt.Errorf("get user: %w", core_postgres_pool_adapters.MapErrors(pgErr))

	handler.ErrorResponse(internalErr, "failed to get user")

	require.Equal(t, http.StatusInternalServerError, recorder.Code)
	require.NotContains(t, recorder.Body.String(), "app.users")
	require.NotContains(t, recorder.Body.String(), "does not exist")
}
