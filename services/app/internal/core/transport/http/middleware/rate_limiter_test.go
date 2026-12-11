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
