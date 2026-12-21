package places_geocoder

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

// newTestNominatimClient returns a client pointed at a test server without
// real rate-limit waits.
func newTestNominatimClient(baseURL string) *NominatimClient {
	client := NewNominatimClient()
	client.BaseURL = baseURL
	client.sleep = func(context.Context, time.Duration) error { return nil }
	return client
}

func TestNominatimClient_GeocodeSuccess(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		assert.Equal(t, "Nizhny Novgorod", query.Get("q"))
		assert.Equal(t, "jsonv2", query.Get("format"))
		assert.Equal(t, "1", query.Get("limit"))
		assert.Equal(t, "en", query.Get("accept-language"))
		assert.Contains(t, r.Header.Get("User-Agent"), "TripMate")

		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`[{"boundingbox":["56.18","56.42","43.75","44.25"],"display_name":"Nizhny Novgorod, Nizhny Novgorod Oblast, Russia"}]`))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	client := newTestNominatimClient(server.URL)

	resolved, err := client.Geocode(context.Background(), "Nizhny Novgorod")

	require.NoError(t, err)
	assert.Equal(t, "Nizhny Novgorod", resolved.Name)
	assert.Equal(t, "56.18,43.75,56.42,44.25", resolved.BBox)
}

func TestNominatimClient_GeocodeEmptyResult(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`[]`))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	client := newTestNominatimClient(server.URL)

	_, err := client.Geocode(context.Background(), "Atlantis")

	require.ErrorIs(t, err, core_errors.ErrGeocodingFailed)
	assert.Contains(t, err.Error(), "no result")
}

func TestNominatimClient_GeocodeHTTPError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	t.Cleanup(server.Close)

	client := newTestNominatimClient(server.URL)

	_, err := client.Geocode(context.Background(), "Atlantis")

	require.ErrorIs(t, err, core_errors.ErrGeocodingFailed)
	assert.Contains(t, err.Error(), "503")
}

func TestNominatimClient_GeocodeMalformedJSON(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{"not":"a list"`))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	client := newTestNominatimClient(server.URL)

	_, err := client.Geocode(context.Background(), "Atlantis")

	require.ErrorIs(t, err, core_errors.ErrGeocodingFailed)
	assert.Contains(t, err.Error(), "decode response")
}

func TestNominatimClient_CachesSuccessfulResults(t *testing.T) {
	t.Parallel()

	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`[{"boundingbox":["56.18","56.42","43.75","44.25"]}]`))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	client := newTestNominatimClient(server.URL)

	first, err := client.Geocode(context.Background(), "Nizhny Novgorod")
	require.NoError(t, err)
	second, err := client.Geocode(context.Background(), " nizhny   novgorod ")
	require.NoError(t, err)

	assert.Equal(t, first, second)
	assert.EqualValues(t, 1, requests.Load())
}

func TestNominatimClient_RateLimitsRequests(t *testing.T) {
	t.Parallel()

	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`[{"boundingbox":["56.18","56.42","43.75","44.25"]}]`))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	client := newTestNominatimClient(server.URL)
	now := time.Date(2026, time.December, 14, 12, 0, 0, 0, time.UTC)
	client.now = func() time.Time { return now }
	var slept []time.Duration
	client.sleep = func(_ context.Context, duration time.Duration) error {
		slept = append(slept, duration)
		now = now.Add(duration)
		return nil
	}

	_, err := client.Geocode(context.Background(), "Moscow")
	require.NoError(t, err)
	_, err = client.Geocode(context.Background(), "Kazan")
	require.NoError(t, err)
	_, err = client.Geocode(context.Background(), "Moscow")
	require.NoError(t, err)

	assert.Equal(t, []time.Duration{time.Second}, slept)
	assert.EqualValues(t, 2, requests.Load())
}

func TestNominatimClient_RateLimitHonorsCancellation(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`[{"boundingbox":["56.18","56.42","43.75","44.25"]}]`))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	client := newTestNominatimClient(server.URL)
	client.sleep = nil // use the real context-aware sleeper
	client.MinInterval = time.Hour

	_, err := client.Geocode(context.Background(), "Moscow")
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = client.Geocode(ctx, "Kazan")

	require.ErrorIs(t, err, context.Canceled)
}

func TestCanonicalName(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "Nizhny Novgorod", canonicalName("Nizhny Novgorod, Nizhny Novgorod Oblast, Russia", "nizhny"))
	assert.Equal(t, "Kazan", canonicalName("", " Kazan "))
	assert.Equal(t, "Kazan", canonicalName("  , Russia", "Kazan"))
}

func TestParseNominatimBBox(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		want    string
		values  []string
		wantErr bool
	}{
		{
			name:   "south north west east becomes overpass order",
			values: []string{"56.18", "56.42", "43.75", "44.25"},
			want:   "56.18,43.75,56.42,44.25",
		},
		{
			name:   "swapped corners are normalized",
			values: []string{"56.42", "56.18", "44.25", "43.75"},
			want:   "56.18,43.75,56.42,44.25",
		},
		{
			name:    "wrong value count",
			values:  []string{"56.18", "56.42", "43.75"},
			wantErr: true,
		},
		{
			name:    "non-numeric value",
			values:  []string{"56.18", "north", "43.75", "44.25"},
			wantErr: true,
		},
		{
			name:    "out of range latitude",
			values:  []string{"-100", "-90", "43.75", "44.25"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := parseNominatimBBox(tt.values)
			if tt.wantErr {
				require.ErrorIs(t, err, core_errors.ErrGeocodingFailed)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

// FuzzCityKey checks that the cache key is a stable, lowercase, single-spaced
// form of the input: re-keying a key must not change it, or two spellings of
// one city could occupy two cache entries.
func FuzzCityKey(f *testing.F) {
	for _, seed := range []string{"Nizhny Novgorod", "  MOSCOW ", "Санкт-Петербург", "", "   ", "Tver, Russia"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, city string) {
		key := cityKey(city)
		assert.Equal(t, key, cityKey(key), "the key must be idempotent")
		assert.Equal(t, strings.ToLower(key), key)
		assert.Equal(t, strings.Join(strings.Fields(key), " "), key)
		if strings.TrimSpace(city) == "" {
			assert.Empty(t, key)
			return
		}
		assert.NotEmpty(t, key)
	})
}
