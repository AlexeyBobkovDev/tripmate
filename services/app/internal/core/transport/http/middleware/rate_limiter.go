package core_middleware

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// Window is a fixed time interval that counts the requests observed in it.
type Window struct {
	start     time.Time
	end       time.Time
	reqAmount int
}

// NewWindow starts an empty window of the given size at the current time.
func NewWindow(windowSize time.Duration) *Window {
	start := time.Now()
	return &Window{
		start:     start,
		end:       start.Add(windowSize),
		reqAmount: 0,
	}
}

// RateLimiter enforces MaxReqAmount requests per WindowSize for a single key
// using a sliding window counter. It is not safe for concurrent use;
// RateLimiterStore serializes access.
type RateLimiter struct {
	prevWindow   *Window
	curWindow    *Window
	WindowSize   time.Duration
	MaxReqAmount int
}

// NewRateLimiter returns a limiter allowing maxReqAmount requests per
// windowSize.
func NewRateLimiter(
	maxReqAmount int,
	windowSize time.Duration,
) *RateLimiter {
	return &RateLimiter{
		prevWindow:   NewWindow(windowSize),
		curWindow:    NewWindow(windowSize),
		MaxReqAmount: maxReqAmount,
		WindowSize:   windowSize,
	}
}

// slidingWindowCounterAlgorithm estimates the request rate by weighting the
// previous window's count with the fraction of it still inside the sliding
// window.
func slidingWindowCounterAlgorithm(
	prevWindow *Window,
	curWindow *Window,
) float64 {
	windowSize := prevWindow.end.Sub(prevWindow.start).Seconds()
	elapsed := time.Since(curWindow.start).Seconds()
	weight := 1 - elapsed/windowSize

	if weight < 0 {
		weight = 0
	}

	return float64(curWindow.reqAmount) + float64(prevWindow.reqAmount)*weight
}

// IsAllowed reports whether one more request fits in the current window,
// rolling the window over first when it has expired. It does not count the
// request; call Add after allowing it.
func (l *RateLimiter) IsAllowed() bool {
	if time.Now().After(l.curWindow.end) {
		l.Reset()
	}
	if slidingWindowCounterAlgorithm(
		l.prevWindow,
		l.curWindow,
	)+1 <= float64(l.MaxReqAmount) {
		return true
	}

	return false
}

// Add records one request in the current window.
func (l *RateLimiter) Add() {
	l.curWindow.reqAmount++
}

// Reset moves the current window to previous and starts a fresh window.
func (l *RateLimiter) Reset() {
	l.prevWindow = l.curWindow
	l.curWindow = NewWindow(l.WindowSize)
}

// RateLimiterStore keeps one RateLimiter per user key and is safe for
// concurrent use.
type RateLimiterStore struct {
	users        map[string]*RateLimiter
	mu           sync.RWMutex
	WindowSize   time.Duration
	MaxReqAmount int
}

func (s *RateLimiterStore) addUser(user string) {
	if _, ok := s.users[user]; !ok {
		s.users[user] = NewRateLimiter(s.MaxReqAmount, s.WindowSize)
	}
}

func (s *RateLimiterStore) increase(user string) {
	s.users[user].Add()
}

func (s *RateLimiterStore) isAllowed(user string) bool {
	return s.users[user].IsAllowed()
}

// Allow admits user's request and counts it when the limit permits, reporting
// whether it was admitted.
func (s *RateLimiterStore) Allow(user string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.addUser(user)

	if s.isAllowed(user) {
		s.increase(user)
		return true
	}
	return false
}

// NewRateLimiterStore returns an empty store enforcing maxReqAmount requests
// per windowSize for each user.
func NewRateLimiterStore(
	maxReqAmount int,
	windowSize time.Duration,
) *RateLimiterStore {
	return &RateLimiterStore{
		users:        make(map[string]*RateLimiter),
		MaxReqAmount: maxReqAmount,
		WindowSize:   windowSize,
	}
}

func getUserIP(r *http.Request) (string, error) {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "", err
	}

	return ip, nil
}

func getUserIDFromToken(token string) (string, error) {
	// This is a stub until authentication is implemented: the real
	// implementation will validate the token and return its subject.
	return "123", nil
}

// RateLimiterMiddleware limits requests per authenticated user, falling back
// to the client IP when no Authorization header is present. It skips OPTIONS
// requests, responds 429 when the limit is exceeded, and 500 when the limit key
// cannot be determined.
func RateLimiterMiddleware(
	maxReqAmount int,
	windowSize time.Duration,
) Middleware {
	rateLimiterStore := NewRateLimiterStore(
		maxReqAmount,
		windowSize,
	)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodOptions {
				next.ServeHTTP(rw, r)
				return
			}

			var (
				rateLimitKey string
				err          error
			)
			if token := r.Header.Get("Authorization"); token != "" {
				rateLimitKey, err = getUserIDFromToken(token)
			} else {
				rateLimitKey, err = getUserIP(r)
			}
			if err != nil {
				http.Error(
					rw,
					"internal server error",
					http.StatusInternalServerError,
				)
				return
			}

			if !rateLimiterStore.Allow(rateLimitKey) {
				http.Error(
					rw,
					"Too many requests. Please wait for a while",
					http.StatusTooManyRequests,
				)
				return
			}

			next.ServeHTTP(rw, r)
		})
	}
}
