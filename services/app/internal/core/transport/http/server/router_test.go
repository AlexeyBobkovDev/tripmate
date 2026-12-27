package core_server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	core_middleware "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/http/middleware"
)

// APIRouter.RegisterRoutes wraps every route with r.Middlewares, and
// HTTPServer.RegisterRouters wraps the whole router mux with the same
// middlewares again - so a middleware configured on the router runs twice per
// request.
func TestAPIRouter_RunsMiddlewareOnce(t *testing.T) {
	runs := 0
	countingMiddleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			runs++
			next.ServeHTTP(w, r)
		})
	}

	router := NewAPIRouter(APIVersionV1)
	router.Middlewares = []core_middleware.Middleware{countingMiddleware}
	router.RegisterRoutes(&Route{
		Method: http.MethodGet,
		Path:   "/probe",
		Handler: func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	})

	server := NewHTTPServer(Config{Addr: ":0"}, nil)
	server.RegisterRouters(router)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/probe", nil)
	server.Handler().ServeHTTP(recorder, request)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, 1, runs, "the router middleware must run exactly once per request")
}
