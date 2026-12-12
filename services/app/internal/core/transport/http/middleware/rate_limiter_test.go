package core_middleware

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	core_logger "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/logger"
)

// newTestRequest builds a request with a controllable method and client
// address, which are the only two inputs RateLimiterMiddleware reads.
func newTestRequest(t *testing.T, method, remoteAddr string) *http.Request {
	t.Helper()

	request := httptest.NewRequestWithContext(t.Context(), method, "/", nil)
	request.RemoteAddr = remoteAddr
	return request
}

// serveStatus runs the handler and returns the response status code.
func serveStatus(handler http.Handler, request *http.Request) int {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Code
}

// okHandler is the "next" handler for tests that only care about the
// middleware's decision.
func okHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}
}

// An OPTIONS request is a CORS preflight, not a rate-limited API call. It must
// be passed to the next handler exactly once.
func TestRateLimiterMiddleware_OptionsIsHandledOnce(t *testing.T) {
	handlerCalls := 0
	handler := RateLimiterMiddleware(10, time.Minute)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalls++
		w.WriteHeader(http.StatusNoContent)
	}))

	status := serveStatus(handler, newTestRequest(t, http.MethodOptions, "192.0.2.1:1234"))

	assert.Equal(t, http.StatusNoContent, status)
	assert.Equal(t, 1, handlerCalls, "an OPTIONS request must reach the next handler exactly once")
}

func TestRateLimiterMiddleware_LimitsPerClient(t *testing.T) {
	handler := RateLimiterMiddleware(1, time.Minute)(okHandler())

	assert.Equal(
		t,
		http.StatusOK,
		serveStatus(handler, newTestRequest(t, http.MethodGet, "192.0.2.1:1234")),
	)
	assert.Equal(
		t,
		http.StatusTooManyRequests,
		serveStatus(handler, newTestRequest(t, http.MethodGet, "192.0.2.1:1234")),
		"the second request exceeds the limit",
	)
	assert.Equal(
		t,
		http.StatusOK,
		serveStatus(handler, newTestRequest(t, http.MethodGet, "192.0.2.2:1234")),
		"different clients must have independent buckets",
	)
}

func TestRateLimiterMiddleware_RejectsAnInvalidRemoteAddr(t *testing.T) {
	handler := RateLimiterMiddleware(1, time.Minute)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("the next handler must not run when the client address is invalid")
	}))

	status := serveStatus(handler, newTestRequest(t, http.MethodGet, "not-an-address"))

	assert.Equal(t, http.StatusInternalServerError, status)
}

func TestRateLimiterMiddleware_AuthorizationTokenIsTheKey(t *testing.T) {
	handler := RateLimiterMiddleware(1, time.Minute)(okHandler())
	do := func(remoteAddr string) int {
		request := newTestRequest(t, http.MethodGet, remoteAddr)
		request.Header.Set("Authorization", "Bearer token")
		return serveStatus(handler, request)
	}

	assert.Equal(t, http.StatusOK, do("192.0.2.1:1234"))
	assert.Equal(
		t,
		http.StatusTooManyRequests,
		do("192.0.2.2:1234"),
		"the same token must share one bucket even from another IP",
	)
}

func TestNewWindow(t *testing.T) {
	before := time.Now()
	window := NewWindow(time.Minute)
	after := time.Now()

	assert.Equal(t, 0, window.reqAmount)
	assert.False(t, window.start.Before(before))
	assert.False(t, window.start.After(after))
	assert.Equal(t, time.Minute, window.end.Sub(window.start))
}

func TestSlidingWindowCounterAlgorithm(t *testing.T) {
	windowSize := time.Minute

	tests := []struct {
		name       string
		prevAmount int
		curAmount  int
		elapsed    time.Duration
		want       float64
	}{
		{name: "no previous requests", prevAmount: 0, curAmount: 4, elapsed: 30 * time.Second, want: 4},
		{name: "no current requests decays the previous window", prevAmount: 4, curAmount: 0, elapsed: 30 * time.Second, want: 2},
		{name: "full weight at the start of the window", prevAmount: 4, curAmount: 1, elapsed: 0, want: 5},
		{name: "half weight halfway through the window", prevAmount: 4, curAmount: 1, elapsed: 30 * time.Second, want: 3},
		{name: "zero weight at the end of the window", prevAmount: 4, curAmount: 1, elapsed: windowSize, want: 1},
		{name: "weight is clamped when the window is over", prevAmount: 4, curAmount: 1, elapsed: 2 * windowSize, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			prev := &Window{start: now.Add(-windowSize), end: now, reqAmount: tt.prevAmount}
			cur := &Window{start: now.Add(-tt.elapsed), end: now.Add(windowSize - tt.elapsed), reqAmount: tt.curAmount}

			assert.InDelta(t, tt.want, slidingWindowCounterAlgorithm(prev, cur), 1e-6)
		})
	}
}

func TestRateLimiter_IsAllowedAndAdd(t *testing.T) {
	limiter := NewRateLimiter(2, time.Minute)

	assert.True(t, limiter.IsAllowed())
	limiter.Add()
	assert.True(t, limiter.IsAllowed())
	limiter.Add()
	assert.False(t, limiter.IsAllowed(), "the third request exceeds the limit")
}

func TestRateLimiter_IsAllowedResetsAnExpiredWindow(t *testing.T) {
	limiter := NewRateLimiter(2, time.Minute)
	limiter.prevWindow.reqAmount = 0
	limiter.curWindow.reqAmount = 1
	limiter.curWindow.start = time.Now().Add(-2 * time.Minute)
	limiter.curWindow.end = time.Now().Add(-time.Minute)

	assert.True(t, limiter.IsAllowed())
	assert.Equal(t, 1, limiter.prevWindow.reqAmount, "the expired window must become the previous one")
	assert.Equal(t, 0, limiter.curWindow.reqAmount, "a fresh window must start empty")
}

// After more than one idle window, requests from the stale window must not be
// counted with full weight: the sliding window approximation only applies to
// the immediately preceding window.
func TestRateLimiter_IsAllowedForgetsWindowsOlderThanOneWindow(t *testing.T) {
	limiter := NewRateLimiter(1, time.Minute)

	now := time.Now()
	limiter.prevWindow = &Window{
		start:     now.Add(-3 * time.Minute),
		end:       now.Add(-2 * time.Minute),
		reqAmount: 0,
	}
	limiter.curWindow = &Window{
		start:     now.Add(-2*time.Minute - 30*time.Second),
		end:       now.Add(-90 * time.Second),
		reqAmount: 1,
	}

	assert.True(t, limiter.IsAllowed(), "a request from more than one window ago must not count")
}

func TestRateLimiter_Reset(t *testing.T) {
	limiter := NewRateLimiter(1, time.Minute)
	limiter.Add()
	oldCurrent := limiter.curWindow

	limiter.Reset()

	assert.Same(t, oldCurrent, limiter.prevWindow)
	assert.NotSame(t, oldCurrent, limiter.curWindow)
	assert.Equal(t, 0, limiter.curWindow.reqAmount)
}

func TestRateLimiterStore_Allow(t *testing.T) {
	store := NewRateLimiterStore(2, time.Minute)

	assert.True(t, store.Allow("user-1"))
	assert.True(t, store.Allow("user-1"))
	assert.False(t, store.Allow("user-1"), "the third request exceeds the limit")
	assert.True(t, store.Allow("user-2"), "other users must have independent buckets")
	assert.Len(t, store.users, 2)
}

func TestRateLimiterStore_AllowIsConcurrencySafe(t *testing.T) {
	const (
		limit      = 5
		goroutines = 50
	)
	store := NewRateLimiterStore(limit, time.Minute)

	var allowed atomic.Int64
	var wg sync.WaitGroup

	for range goroutines {
		wg.Go(func() {
			if store.Allow("user") {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()

	assert.Equal(t, int64(limit), allowed.Load(), "exactly the limit must be allowed under concurrency")
}

func TestGetUserIP(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		want       string
		wantErr    bool
	}{
		{name: "ipv4 with port", remoteAddr: "192.0.2.1:1234", want: "192.0.2.1"},
		{name: "ipv6 with port", remoteAddr: "[2001:db8::1]:443", want: "2001:db8::1"},
		{name: "missing port", remoteAddr: "192.0.2.1", wantErr: true},
		{name: "empty", remoteAddr: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := getUserIP(newTestRequest(t, http.MethodGet, tt.remoteAddr))
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNewConfig(t *testing.T) {
	tests := []struct {
		name         string
		maxReqAmount string
		windowSize   string
		want         Config
		wantErr      bool
	}{
		{
			name:         "reads the environment",
			maxReqAmount: "10",
			windowSize:   "1m",
			want:         Config{MaxReqAmount: 10, WindowSize: time.Minute},
		},
		{name: "requires both variables", wantErr: true},
		{name: "rejects a malformed window size", maxReqAmount: "10", windowSize: "not-a-duration", wantErr: true},
		{name: "rejects a non-positive request amount", maxReqAmount: "0", windowSize: "1m", wantErr: true},
		{name: "rejects a non-positive window size", maxReqAmount: "10", windowSize: "0s", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("MAX_REQUESTS_AMOUNT", tt.maxReqAmount)
			t.Setenv("WINDOW_SIZE", tt.windowSize)

			config, err := NewConfig()

			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, Config{}, config)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, config)
		})
	}

	t.Run("must variant returns the parsed config", func(t *testing.T) {
		t.Setenv("MAX_REQUESTS_AMOUNT", "7")
		t.Setenv("WINDOW_SIZE", "30s")

		assert.Equal(t, Config{MaxReqAmount: 7, WindowSize: 30 * time.Second}, NewConfigMust())
	})

	t.Run("must variant panics on an invalid config", func(t *testing.T) {
		t.Setenv("MAX_REQUESTS_AMOUNT", "0")
		t.Setenv("WINDOW_SIZE", "1m")

		require.Panics(t, func() {
			NewConfigMust()
		})
	})
}

func TestChainMiddleware(t *testing.T) {
	t.Run("no middlewares returns the handler", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		ChainMiddleware(okHandler()).ServeHTTP(recorder, newTestRequest(t, http.MethodGet, ""))

		assert.Equal(t, http.StatusOK, recorder.Code)
	})

	t.Run("middlewares run in declaration order", func(t *testing.T) {
		var order []string
		record := func(name string) Middleware {
			return func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					order = append(order, name)
					next.ServeHTTP(w, r)
				})
			}
		}

		chained := ChainMiddleware(okHandler(), record("first"), record("second"))
		chained.ServeHTTP(httptest.NewRecorder(), newTestRequest(t, http.MethodGet, ""))

		assert.Equal(t, []string{"first", "second"}, order)
	})
}

func TestCORSMiddleware(t *testing.T) {
	config := CORSConfig{
		Origins: []string{"https://tripmate.example"},
		Methods: []string{http.MethodGet, http.MethodPost},
		Headers: []string{"Content-Type", "Authorization"},
	}
	nextCalls := 0
	handler := CORSMiddleware(config)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalls++
		w.WriteHeader(http.StatusOK)
	}))

	t.Run("allowed origin gets the CORS headers", func(t *testing.T) {
		nextCalls = 0
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		request.Header.Set("Origin", "https://tripmate.example")
		recorder := httptest.NewRecorder()

		handler.ServeHTTP(recorder, request)

		assert.Equal(t, 1, nextCalls)
		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Equal(t, "Origin", recorder.Header().Get("Vary"))
		assert.Equal(t, "https://tripmate.example", recorder.Header().Get("Access-Control-Allow-Origin"))
		assert.Contains(t, recorder.Header().Get("Access-Control-Allow-Methods"), http.MethodGet)
		assert.Contains(t, recorder.Header().Get("Access-Control-Allow-Headers"), "Content-Type")
	})

	t.Run("disallowed origin is forbidden", func(t *testing.T) {
		nextCalls = 0
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		request.Header.Set("Origin", "https://evil.example")
		recorder := httptest.NewRecorder()

		handler.ServeHTTP(recorder, request)

		assert.Equal(t, 0, nextCalls)
		assert.Equal(t, http.StatusForbidden, recorder.Code)
		assert.Empty(t, recorder.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("request without an origin is passed through", func(t *testing.T) {
		nextCalls = 0
		recorder := httptest.NewRecorder()

		handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

		assert.Equal(t, 1, nextCalls)
		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Empty(t, recorder.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("preflight is answered without reaching the handler", func(t *testing.T) {
		nextCalls = 0
		request := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "/", nil)
		request.Header.Set("Origin", "https://tripmate.example")
		request.Header.Set("Access-Control-Request-Method", http.MethodGet)
		recorder := httptest.NewRecorder()

		handler.ServeHTTP(recorder, request)

		assert.Equal(t, 0, nextCalls)
		assert.Equal(t, http.StatusNoContent, recorder.Code)
		assert.Equal(t, "https://tripmate.example", recorder.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("preflight with a disallowed method is forbidden", func(t *testing.T) {
		nextCalls = 0
		request := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "/", nil)
		request.Header.Set("Origin", "https://tripmate.example")
		request.Header.Set("Access-Control-Request-Method", http.MethodDelete)
		recorder := httptest.NewRecorder()

		handler.ServeHTTP(recorder, request)

		assert.Equal(t, 0, nextCalls)
		assert.Equal(t, http.StatusForbidden, recorder.Code)
	})
}

func TestNewCORSConfig(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://a.example,https://b.example")
	t.Setenv("CORS_ALLOWED_METHODS", "GET,POST")
	t.Setenv("CORS_ALLOWED_HEADERS", "Content-Type,Authorization")

	config, err := NewCORSConfig()

	require.NoError(t, err)
	assert.Equal(t, []string{"https://a.example", "https://b.example"}, config.Origins)
	assert.Equal(t, []string{http.MethodGet, http.MethodPost}, config.Methods)
	assert.Equal(t, []string{"Content-Type", "Authorization"}, config.Headers)
	assert.Equal(t, config, NewCORSConfigMust())
}

func TestRequestIDMiddleware(t *testing.T) {
	seen := make([]string, 0, 2)
	handler := RequestIDMiddleware()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Get("X-Request-ID"))
	}))

	for range 2 {
		handler.ServeHTTP(
			httptest.NewRecorder(),
			httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil),
		)
	}

	require.Len(t, seen, 2)
	for _, id := range seen {
		require.Len(t, id, 36, "a UUID string is 36 characters")
		dashes := 0
		for _, symbol := range id {
			if symbol == '-' {
				dashes++
			}
		}
		assert.Equal(t, 4, dashes, "a UUID string has four dashes")
	}
	assert.NotEqual(t, seen[0], seen[1], "every request must get a fresh id")
}

func newTestLogger(t *testing.T) *core_logger.Logger {
	t.Helper()

	logger, err := core_logger.NewLogger(core_logger.Config{
		Folder: t.TempDir(),
		Level:  "debug",
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, logger.Close())
	})

	return logger
}

func TestLoggerMiddleware(t *testing.T) {
	logger := newTestLogger(t)

	handler := LoggerMiddleware(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Same(t, logger, core_logger.FromContext(r.Context()))
		w.WriteHeader(http.StatusNoContent)
	}))

	handler.ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil),
	)
}

func TestRecoveryMiddleware(t *testing.T) {
	t.Run("passes a normal request through", func(t *testing.T) {
		handler := RecoveryMiddleware()(okHandler())
		request := httptest.NewRequestWithContext(
			core_logger.ToContext(t.Context(), newTestLogger(t)),
			http.MethodGet,
			"/",
			nil,
		)
		recorder := httptest.NewRecorder()

		handler.ServeHTTP(recorder, request)

		assert.Equal(t, http.StatusOK, recorder.Code)
	})

	t.Run("recovers a panic and responds with 500", func(t *testing.T) {
		handler := RecoveryMiddleware()(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			panic("boom")
		}))
		request := httptest.NewRequestWithContext(
			core_logger.ToContext(t.Context(), newTestLogger(t)),
			http.MethodGet,
			"/",
			nil,
		)
		recorder := httptest.NewRecorder()

		assert.NotPanics(t, func() {
			handler.ServeHTTP(recorder, request)
		})
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
		assert.Equal(t, "internal server error\n", recorder.Body.String())
	})
}

func TestTraceMiddleware(t *testing.T) {
	logger := newTestLogger(t)
	called := false
	handler := TraceMiddleware()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))
	request := httptest.NewRequestWithContext(
		core_logger.ToContext(t.Context(), logger),
		http.MethodGet,
		"/",
		nil,
	)
	request.Header.Set("X-Request-ID", "request-1")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assert.True(t, called)
	assert.Equal(t, http.StatusOK, recorder.Code)
}
