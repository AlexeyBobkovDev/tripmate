// Package geocoder resolves free-form city names into the canonical city name
// and bounding box of an import run. It is the first stage of the pipeline:
// the service reads the result, asks a provider for that area and stores the
// places through the repository. Requests are cached in memory and spaced at
// least one second apart, as the public Nominatim policy requires.
package places_geocoder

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
	"sync"
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

const (
	// defaultNominatimURL is the public Nominatim search endpoint.
	defaultNominatimURL = "https://nominatim.openstreetmap.org/search"
	// nominatimUserAgent identifies the collector politely to Nominatim.
	nominatimUserAgent = "TripMate places collector/1.0 (+https://github.com/AlexeyBobkovDev/tripmate)"
	// defaultNominatimInterval keeps requests at or below one per second, as
	// the public Nominatim usage policy requires.
	defaultNominatimInterval = time.Second
	// maxNominatimResponse bounds how much of a response is decoded.
	maxNominatimResponse = 1 << 20
)

// Geocoding errors wrap core_errors.ErrGeocodingFailed, shared with the import
// service, and keep the HTTP, JSON or empty-result cause when there is one.

// Geocoder resolves a free-form city name to a canonical city.
type Geocoder interface {
	// Geocode returns the canonical English name and the bounding box of
	// city. It must honor ctx and return an error wrapping
	// core_errors.ErrGeocodingFailed when the city cannot be resolved.
	Geocode(ctx context.Context, city string) (domain.City, error)
}

// NominatimClient geocodes city names through the public Nominatim API. It
// caches successful results in memory and serializes requests so that they are
// spaced at least MinInterval apart.
type NominatimClient struct {
	// lastRequest is the time of the previous request, guarded by mu.
	lastRequest time.Time
	// HTTPClient performs requests. A nil value uses a client with a 30 second
	// timeout.
	HTTPClient *http.Client
	// now and sleep are injectable for tests.
	now   func() time.Time
	sleep func(context.Context, time.Duration) error
	// cache maps a normalized city name to its resolved city, guarded by mu.
	cache map[string]domain.City
	// BaseURL is the search endpoint. An empty value uses the public
	// Nominatim endpoint.
	BaseURL string
	// UserAgent is sent with every request. An empty value uses a polite
	// default that identifies TripMate.
	UserAgent string
	// MinInterval is the minimum time between two requests. Values below one
	// second, including zero, use one second.
	MinInterval time.Duration
	// mu guards lastRequest and cache; requestMu serializes network calls.
	mu        sync.Mutex
	requestMu sync.Mutex
}

// NewNominatimClient returns a client for the public Nominatim API with a
// polite user agent, an in-memory cache and one request per second.
func NewNominatimClient() *NominatimClient {
	return &NominatimClient{
		HTTPClient:  &http.Client{Timeout: 30 * time.Second},
		BaseURL:     defaultNominatimURL,
		UserAgent:   nominatimUserAgent,
		MinInterval: defaultNominatimInterval,
		cache:       make(map[string]domain.City),
		now:         time.Now,
		sleep:       sleepContext,
	}
}

// Geocode returns the canonical city name and bounding box for city.
// Successful results are cached by normalized city name, so repeated calls for
// the same city do not hit the network. Different cities are serialized and
// spaced at least MinInterval apart.
func (c *NominatimClient) Geocode(ctx context.Context, city string) (domain.City, error) {
	key := cityKey(city)
	if key == "" {
		return domain.City{}, fmt.Errorf("%w: empty city name", core_errors.ErrGeocodingFailed)
	}
	if resolved, ok := c.cached(key); ok {
		return resolved, nil
	}

	c.requestMu.Lock()
	defer c.requestMu.Unlock()

	if resolved, ok := c.cached(key); ok {
		return resolved, nil
	}
	if err := c.waitForSlot(ctx); err != nil {
		return domain.City{}, err
	}

	resolved, err := c.query(ctx, city)
	if err != nil {
		return domain.City{}, err
	}
	c.store(key, resolved)
	return resolved, nil
}

// nominatimResult is one entry of a Nominatim JSON response.
type nominatimResult struct {
	// DisplayName is the full place name, in English because the request
	// asks for it.
	DisplayName string `json:"display_name"`
	// BoundingBox is south,north,west,east as decimal strings.
	BoundingBox []string `json:"boundingbox"`
}

// query performs one Nominatim request and returns the validated city. The
// display name is requested in English so the stored city name is the correct
// English one whatever language the input was in.
func (c *NominatimClient) query(ctx context.Context, city string) (domain.City, error) {
	endpoint, err := url.Parse(c.baseURL())
	if err != nil {
		return domain.City{}, fmt.Errorf("%w: parse endpoint: %w", core_errors.ErrGeocodingFailed, err)
	}
	params := endpoint.Query()
	params.Set("q", city)
	params.Set("format", "jsonv2")
	params.Set("limit", "1")
	params.Set("accept-language", "en")
	endpoint.RawQuery = params.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return domain.City{}, fmt.Errorf("%w: build request: %w", core_errors.ErrGeocodingFailed, err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", c.userAgent())

	response, err := c.client().Do(request)
	if err != nil {
		return domain.City{}, fmt.Errorf("%w: request: %w", core_errors.ErrGeocodingFailed, err)
	}
	defer func() {
		if closeErr := response.Body.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()

	if response.StatusCode != http.StatusOK {
		return domain.City{}, fmt.Errorf("%w: nominatim returned %s", core_errors.ErrGeocodingFailed, response.Status)
	}

	var results []nominatimResult
	if decodeErr := json.NewDecoder(io.LimitReader(response.Body, maxNominatimResponse)).Decode(&results); decodeErr != nil {
		return domain.City{}, fmt.Errorf("%w: decode response: %w", core_errors.ErrGeocodingFailed, decodeErr)
	}
	if len(results) == 0 {
		return domain.City{}, fmt.Errorf("%w: no result for city %q", core_errors.ErrGeocodingFailed, city)
	}

	bbox, err := parseNominatimBBox(results[0].BoundingBox)
	if err != nil {
		return domain.City{}, err
	}
	return domain.City{Name: canonicalName(results[0].DisplayName, city), BBox: bbox}, nil
}

// canonicalName takes the city part of a Nominatim display name, which is its
// first comma separated component, or the trimmed input when it is empty.
func canonicalName(displayName, fallback string) string {
	if part, _, _ := strings.Cut(displayName, ","); strings.TrimSpace(part) != "" {
		return strings.TrimSpace(part)
	}
	return strings.TrimSpace(fallback)
}

// parseNominatimBBox converts Nominatim's south,north,west,east strings into
// the Overpass south,west,north,east order and validates the result.
func parseNominatimBBox(values []string) (string, error) {
	if len(values) != 4 {
		return "", fmt.Errorf("%w: bounding box has %d values, want 4", core_errors.ErrGeocodingFailed, len(values))
	}

	coordinates := make([]float64, 0, len(values))
	for _, value := range values {
		coordinate, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return "", fmt.Errorf("%w: parse bounding box: %w", core_errors.ErrGeocodingFailed, err)
		}
		coordinates = append(coordinates, coordinate)
	}

	south := min(coordinates[0], coordinates[1])
	north := max(coordinates[0], coordinates[1])
	west := min(coordinates[2], coordinates[3])
	east := max(coordinates[2], coordinates[3])

	bbox := fmt.Sprintf("%g,%g,%g,%g", south, west, north, east)
	if err := domain.ValidateBBox(bbox); err != nil {
		return "", fmt.Errorf("%w: %w", core_errors.ErrGeocodingFailed, err)
	}
	return bbox, nil
}

// waitForSlot sleeps until the minimum interval since the previous request has
// passed, then records the new request time. The caller must hold requestMu.
func (c *NominatimClient) waitForSlot(ctx context.Context) error {
	c.mu.Lock()
	last := c.lastRequest
	now := c.currentTime()
	c.mu.Unlock()

	wait := time.Duration(0)
	if !last.IsZero() {
		wait = max(c.minInterval()-now.Sub(last), 0)
	}
	if wait > 0 {
		if err := c.sleepFor(ctx, wait); err != nil {
			return fmt.Errorf("wait for nominatim rate limit: %w", err)
		}
	}

	c.mu.Lock()
	c.lastRequest = c.currentTime()
	c.mu.Unlock()
	return nil
}

// cached returns a cached city.
func (c *NominatimClient) cached(key string) (domain.City, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	resolved, ok := c.cache[key]
	return resolved, ok
}

// store caches a successful city.
func (c *NominatimClient) store(key string, resolved domain.City) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cache == nil {
		c.cache = make(map[string]domain.City)
	}
	c.cache[key] = resolved
}

// client returns the configured HTTP client or a default one.
func (c *NominatimClient) client() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: 30 * time.Second}
}

// baseURL returns the configured endpoint or the public Nominatim endpoint.
func (c *NominatimClient) baseURL() string {
	if c.BaseURL != "" {
		return c.BaseURL
	}
	return defaultNominatimURL
}

// userAgent returns the configured user agent or the polite default.
func (c *NominatimClient) userAgent() string {
	if c.UserAgent != "" {
		return c.UserAgent
	}
	return nominatimUserAgent
}

// minInterval returns the configured request interval, never less than the
// one second required by the public Nominatim policy.
func (c *NominatimClient) minInterval() time.Duration {
	if c.MinInterval > defaultNominatimInterval {
		return c.MinInterval
	}
	return defaultNominatimInterval
}

// currentTime returns the configured clock or time.Now.
func (c *NominatimClient) currentTime() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

// sleepFor waits with the configured sleeper or the context-aware default.
func (c *NominatimClient) sleepFor(ctx context.Context, duration time.Duration) error {
	if c.sleep != nil {
		return c.sleep(ctx, duration)
	}
	return sleepContext(ctx, duration)
}

// cityKey normalizes a city name for cache lookups.
func cityKey(city string) string {
	return strings.ToLower(strings.Join(strings.Fields(city), " "))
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
