package core_middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// An OPTIONS request is a CORS preflight, not a rate-limited API call. It must
// be passed to the next handler exactly once and then stop.
func TestRateLimiterMiddleware_OptionsIsHandledOnce(t *testing.T) {
	handlerCalls := 0
	handler := RateLimiterMiddleware(10, time.Minute)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalls++
		w.WriteHeader(http.StatusNoContent)
	}))

	request := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "/", nil)
	request.RemoteAddr = "192.0.2.1:1234"

	handler.ServeHTTP(httptest.NewRecorder(), request)

	assert.Equal(t, 1, handlerCalls, "an OPTIONS request must reach the next handler exactly once")
}

func TestRateLimiterMiddleware_LimitsPerClient(t *testing.T) {
	handler := RateLimiterMiddleware(1, time.Minute)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	do := func(remoteAddr string) int {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		request.RemoteAddr = remoteAddr
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder.Code
	}

	assert.Equal(t, http.StatusOK, do("192.0.2.1:1234"))
	assert.Equal(t, http.StatusTooManyRequests, do("192.0.2.1:1234"), "the second request exceeds the limit")
	assert.Equal(t, http.StatusOK, do("192.0.2.2:1234"), "different clients must have independent buckets")
}
