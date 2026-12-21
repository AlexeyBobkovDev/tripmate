package places_osm_provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// overpassUserAgent identifies the tool politely to public mirrors.
	overpassUserAgent = "TripMate places sync/1.0 (+https://github.com/AlexeyBobkovDev/tripmate)"
	// defaultOverpassAttempts is the number of tries per mirror.
	defaultOverpassAttempts = 3
	// defaultOverpassBackoff is the first retry delay; it doubles per attempt.
	defaultOverpassBackoff = time.Second
	// defaultOverpassMaxBackoff caps the exponential delay.
	defaultOverpassMaxBackoff = 30 * time.Second
	// defaultOverpassAttemptTimeout bounds one HTTP attempt. It is longer than
	// the 120 second timeout requested inside the Overpass query itself.
	defaultOverpassAttemptTimeout = 150 * time.Second
	// defaultOverpassMaxResponseBytes bounds how much of a response is
	// decoded, so a misbehaving mirror cannot exhaust memory. A city extract
	// is far smaller.
	defaultOverpassMaxResponseBytes = 64 << 20
)

// DefaultOverpassMirrors are probed in order. overpass-api.de is tried first
// because it is the reference instance, but it may permanently reject an
// environment; the remaining mirrors keep the import working.
var DefaultOverpassMirrors = []string{
	"https://overpass-api.de/api/interpreter",
	"https://maps.mail.ru/osm/tools/overpass/api/interpreter",
	"https://overpass.kumi.systems/api/interpreter",
}

// ErrOverpassUnavailable is returned when every mirror failed.
var ErrOverpassUnavailable = errors.New("overpass: all mirrors failed")

// errOverpassStatus reports a non-200 answer from the Overpass API.
var errOverpassStatus = errors.New("query overpass: unexpected status")

// overpassElement is one element of an Overpass JSON response.
type overpassElement struct {
	// Center is the coordinate of ways and relations; nodes use Lat and Lon.
	Center *overpassCenter   `json:"center"`
	Tags   map[string]string `json:"tags"`
	// Timestamp is the last edit time in RFC3339, empty when Overpass omits it.
	Timestamp string `json:"timestamp"`
	// Type is node, way or relation.
	Type string `json:"type"`
	ID   int64  `json:"id"`
	// Lat and Lon are the node coordinates in degrees.
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// overpassCenter is the coordinate Overpass reports for ways and relations.
type overpassCenter struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// overpassResponse is the envelope of an Overpass JSON response. Remark is
// set by Overpass when the query could not be completed, for example after a
// timeout: the elements are then partial and must not be treated as a
// complete fetch.
type overpassResponse struct {
	Remark   string            `json:"remark"`
	Elements []overpassElement `json:"elements"`
}

// ErrOverpassIncomplete is returned when Overpass reports a partial answer.
var ErrOverpassIncomplete = errors.New("overpass: incomplete response")

// OverpassClient queries Overpass mirrors with retries, exponential backoff
// and per-attempt timeouts. The zero value is usable for tests that set only
// Mirrors: missing limits fall back to the defaults.
type OverpassClient struct {
	// HTTPClient performs requests. A nil value uses http.DefaultClient.
	HTTPClient *http.Client
	sleep      func(context.Context, time.Duration) error
	// Mirrors are tried in order until one answers successfully.
	Mirrors []string
	// BaseBackoff is the first retry delay. Zero uses the default.
	BaseBackoff time.Duration
	// MaxBackoff caps the exponential delay. Zero uses the default.
	MaxBackoff time.Duration
	// AttemptTimeout bounds one HTTP attempt. Zero disables the per-attempt
	// timeout.
	AttemptTimeout time.Duration
	// MaxResponseBytes bounds the decoded response body. Zero uses the
	// default.
	MaxResponseBytes int64
	// MaxAttempts is the number of tries per mirror. Values below one mean one
	// try.
	MaxAttempts int
}

// NewOverpassClient returns a client for the given mirrors. Empty arguments use
// DefaultOverpassMirrors.
func NewOverpassClient(mirrors ...string) *OverpassClient {
	cleaned := make([]string, 0, len(mirrors))
	for _, mirror := range mirrors {
		if trimmed := strings.TrimSpace(mirror); trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	if len(cleaned) == 0 {
		cleaned = append(cleaned, DefaultOverpassMirrors...)
	}

	return &OverpassClient{
		HTTPClient:     &http.Client{},
		Mirrors:        cleaned,
		sleep:          sleepContext,
		BaseBackoff:    defaultOverpassBackoff,
		MaxBackoff:     defaultOverpassMaxBackoff,
		AttemptTimeout: defaultOverpassAttemptTimeout,
		MaxAttempts:    defaultOverpassAttempts,
	}
}

// Fetch runs the query against the mirrors in order and returns the first
// successful response. The final error names every mirror tried.
func (c *OverpassClient) Fetch(ctx context.Context, query string) ([]overpassElement, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("query overpass: %w", err)
	}
	if len(c.Mirrors) == 0 {
		return nil, fmt.Errorf("%w: no mirrors configured", ErrOverpassUnavailable)
	}

	failures := make([]error, 0, len(c.Mirrors))
	for _, mirror := range c.Mirrors {
		elements, err := c.fetchMirror(ctx, mirror, query)
		if err == nil {
			return elements, nil
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, fmt.Errorf("query overpass: %w", ctxErr)
		}
		failures = append(failures, fmt.Errorf("%s: %w", mirror, err))
	}

	// Join the per-mirror errors so callers keep matching the causes, such as
	// ErrOverpassIncomplete, with errors.Is.
	return nil, fmt.Errorf("%w: %w", ErrOverpassUnavailable, errors.Join(failures...))
}

// fetchMirror tries one mirror with retries and exponential backoff. A
// Retry-After header overrides the next delay.
func (c *OverpassClient) fetchMirror(ctx context.Context, mirror, query string) ([]overpassElement, error) {
	attempts := max(c.MaxAttempts, 1)
	delay := c.baseBackoff()
	maxBackoff := c.maxBackoff()

	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		if attempt > 1 {
			if err := c.wait(ctx, delay); err != nil {
				return nil, fmt.Errorf("wait before retry: %w", err)
			}
			delay = min(delay*2, maxBackoff)
		}

		elements, retryAfter, err := c.attempt(ctx, mirror, query)
		if err == nil {
			return elements, nil
		}
		lastErr = err
		if retryAfter > 0 {
			delay = retryAfter
		}
		if !retryableOverpassError(err) {
			break
		}
	}

	return nil, lastErr
}

// baseBackoff returns the configured first retry delay or the default.
func (c *OverpassClient) baseBackoff() time.Duration {
	if c.BaseBackoff > 0 {
		return c.BaseBackoff
	}
	return defaultOverpassBackoff
}

// maxBackoff returns the configured delay cap or the default.
func (c *OverpassClient) maxBackoff() time.Duration {
	if c.MaxBackoff > 0 {
		return c.MaxBackoff
	}
	return defaultOverpassMaxBackoff
}

// maxResponseBytes returns the configured body limit or the default.
func (c *OverpassClient) maxResponseBytes() int64 {
	if c.MaxResponseBytes > 0 {
		return c.MaxResponseBytes
	}
	return defaultOverpassMaxResponseBytes
}

// attempt performs one HTTP request against one mirror.
func (c *OverpassClient) attempt(
	ctx context.Context,
	mirror string,
	query string,
) (elements []overpassElement, retryAfter time.Duration, err error) {
	attemptCtx := ctx
	if c.AttemptTimeout > 0 {
		var cancel context.CancelFunc
		attemptCtx, cancel = context.WithTimeout(ctx, c.AttemptTimeout)
		defer cancel()
	}

	form := url.Values{}
	form.Set("data", query)

	request, err := http.NewRequestWithContext(attemptCtx, http.MethodPost, mirror, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, 0, fmt.Errorf("build request: %w", err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", overpassUserAgent)

	client := c.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}

	response, err := client.Do(request)
	if err != nil {
		return nil, 0, fmt.Errorf("request: %w", err)
	}
	defer func() {
		if closeErr := response.Body.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()

	if response.StatusCode != http.StatusOK {
		return nil, parseRetryAfter(response.Header.Get("Retry-After")), &overpassStatusError{
			status:     response.StatusCode,
			statusText: response.Status,
		}
	}

	// A truncated body fails to decode, which is the point: a response cut
	// at the limit must never be mistaken for a complete fetch.
	var payload overpassResponse
	limitedBody := io.LimitReader(response.Body, c.maxResponseBytes())
	if decodeErr := json.NewDecoder(limitedBody).Decode(&payload); decodeErr != nil {
		return nil, 0, fmt.Errorf("decode response: %w", decodeErr)
	}
	if payload.Remark != "" {
		return nil, 0, fmt.Errorf("%w: %s", ErrOverpassIncomplete, payload.Remark)
	}

	return payload.Elements, 0, nil
}

// overpassStatusError is a non-200 Overpass answer.
type overpassStatusError struct {
	statusText string
	status     int
}

// Error returns the failed status line.
func (e *overpassStatusError) Error() string {
	return fmt.Sprintf("%v: %s", errOverpassStatus, e.statusText)
}

// retryable reports whether the same mirror may answer successfully later.
func (e *overpassStatusError) retryable() bool {
	return e.status == http.StatusTooManyRequests ||
		e.status == http.StatusRequestTimeout ||
		e.status >= http.StatusInternalServerError
}

// retryableOverpassError reports whether another attempt may succeed.
func retryableOverpassError(err error) bool {
	if statusErr, ok := errors.AsType[*overpassStatusError](err); ok {
		return statusErr.retryable()
	}
	if errors.Is(err, context.Canceled) {
		return false
	}
	return true
}

// parseRetryAfter accepts both the delay-seconds and HTTP-date forms.
func parseRetryAfter(value string) time.Duration {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}

	if seconds, err := strconv.Atoi(value); err == nil {
		if seconds <= 0 {
			return 0
		}
		return time.Duration(seconds) * time.Second
	}

	if when, err := http.ParseTime(value); err == nil {
		if delay := time.Until(when); delay > 0 {
			return delay
		}
	}
	return 0
}

// wait sleeps unless the context is canceled first.
func (c *OverpassClient) wait(ctx context.Context, duration time.Duration) error {
	if c.sleep != nil {
		return c.sleep(ctx, duration)
	}
	return sleepContext(ctx, duration)
}

// sleepContext waits for duration or until the context is done.
func sleepContext(ctx context.Context, duration time.Duration) error {
	if duration <= 0 {
		return nil
	}

	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
