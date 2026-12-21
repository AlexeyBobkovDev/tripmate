package places_osm_provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestOverpassClient returns a client with fast retries for tests.
func newTestOverpassClient(mirrors ...string) *OverpassClient {
	client := NewOverpassClient(mirrors...)
	client.MaxAttempts = 2
	client.BaseBackoff = time.Millisecond
	client.MaxBackoff = time.Millisecond
	client.AttemptTimeout = time.Second
	client.sleep = func(context.Context, time.Duration) error { return nil }
	return client
}

// overpassJSON writes a minimal successful Overpass response.
func overpassJSON(t *testing.T, w http.ResponseWriter, body string) {
	t.Helper()

	w.Header().Set("Content-Type", "application/json")
	_, err := w.Write([]byte(body))
	assert.NoError(t, err)
}

func TestOverpassClient_BoundsTheResponseBody(t *testing.T) {
	t.Parallel()
	body := `{"elements":[{"type":"node","id":1,"lat":56.3,"lon":44.0,"tags":{"name":"Парк","leisure":"park"}}]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		overpassJSON(t, w, body)
	}))
	t.Cleanup(server.Close)

	client := newTestOverpassClient(server.URL)

	// A body cut at the limit must fail loudly instead of looking complete.
	client.MaxResponseBytes = int64(len(body)) - 10
	elements, err := client.Fetch(context.Background(), "query")
	require.Error(t, err)
	assert.Nil(t, elements)

	// The same response decodes fine under the default limit.
	client.MaxResponseBytes = 0
	elements, err = client.Fetch(context.Background(), "query")
	require.NoError(t, err)
	require.Len(t, elements, 1)
}

func TestSleepContextStopsOnCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	start := time.Now()
	err := sleepContext(ctx, time.Hour)

	require.ErrorIs(t, err, context.Canceled)
	assert.Less(t, time.Since(start), time.Second)
}

func TestOverpassClient_FallsBackToTheNextMirror(t *testing.T) {
	t.Parallel()

	var firstRequests atomic.Int64
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		firstRequests.Add(1)
		http.Error(w, "mirror down", http.StatusBadGateway)
	}))
	t.Cleanup(first.Close)

	var secondRequests atomic.Int64
	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		secondRequests.Add(1)
		overpassJSON(t, w, `{"elements":[{"type":"node","id":1,"lat":56.3,"lon":44.0,"tags":{"name":"Парк","leisure":"park"}}]}`)
	}))
	t.Cleanup(second.Close)

	client := newTestOverpassClient(first.URL, second.URL)

	elements, err := client.Fetch(context.Background(), "query")

	require.NoError(t, err)
	require.Len(t, elements, 1)
	assert.EqualValues(t, 2, firstRequests.Load())
	assert.EqualValues(t, 1, secondRequests.Load())
}

func TestOverpassClient_NamesEveryMirrorInTheFinalError(t *testing.T) {
	t.Parallel()

	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	t.Cleanup(first.Close)

	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	t.Cleanup(second.Close)

	client := newTestOverpassClient(first.URL, second.URL)

	_, err := client.Fetch(context.Background(), "query")

	require.ErrorIs(t, err, ErrOverpassUnavailable)
	assert.Contains(t, err.Error(), first.URL)
	assert.Contains(t, err.Error(), second.URL)
}

func TestOverpassClient_RespectsRetryAfter(t *testing.T) {
	t.Parallel()

	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if requests.Add(1) == 1 {
			w.Header().Set("Retry-After", "2")
			http.Error(w, "slow down", http.StatusTooManyRequests)
			return
		}
		overpassJSON(t, w, `{"elements":[]}`)
	}))
	t.Cleanup(server.Close)

	client := NewOverpassClient(server.URL)
	client.MaxAttempts = 2
	client.BaseBackoff = time.Millisecond
	client.AttemptTimeout = time.Second
	var slept []time.Duration
	client.sleep = func(_ context.Context, duration time.Duration) error {
		slept = append(slept, duration)
		return nil
	}

	_, err := client.Fetch(context.Background(), "query")

	require.NoError(t, err)
	require.Equal(t, []time.Duration{2 * time.Second}, slept)
}

func TestOverpassClient_DoesNotRetryClientErrors(t *testing.T) {
	t.Parallel()

	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		http.Error(w, "bad request", http.StatusBadRequest)
	}))
	t.Cleanup(server.Close)

	client := newTestOverpassClient(server.URL)
	client.MaxAttempts = 3

	_, err := client.Fetch(context.Background(), "query")

	require.Error(t, err)
	assert.EqualValues(t, 1, requests.Load())
}

func TestOverpassClient_StopsOnCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	client := newTestOverpassClient("http://127.0.0.1:1")

	_, err := client.Fetch(ctx, "query")

	require.ErrorIs(t, err, context.Canceled)
}

func TestOverpassClient_WithoutMirrors(t *testing.T) {
	t.Parallel()

	client := &OverpassClient{}

	_, err := client.Fetch(context.Background(), "query")

	require.ErrorIs(t, err, ErrOverpassUnavailable)
}

func TestParseRetryAfter(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 3*time.Second, parseRetryAfter("3"))
	assert.Equal(t, time.Duration(0), parseRetryAfter(""))
	assert.Equal(t, time.Duration(0), parseRetryAfter("not-a-delay"))
	assert.Equal(t, time.Duration(0), parseRetryAfter("-5"))
}
