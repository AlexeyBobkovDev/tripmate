package places_osm_provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// retryEnricher returns an enricher that records retry delays instead of
// sleeping and points every API at endpoint.
func retryEnricher(endpoint string, delays *[]time.Duration) *WikiEnricher {
	return &WikiEnricher{
		WikipediaAPI: func(string) string { return endpoint },
		WikidataAPI:  endpoint,
		MaxAttempts:  3,
		BaseBackoff:  time.Second,
		MaxBackoff:   10 * time.Second,
		sleep: func(_ context.Context, delay time.Duration) error {
			*delays = append(*delays, delay)
			return nil
		},
	}
}

func TestWikiEnricher_RetriesTransientStatuses(t *testing.T) {
	t.Parallel()

	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		switch requests {
		case 1:
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(http.StatusTooManyRequests)
		case 2:
			w.WriteHeader(http.StatusBadGateway)
		default:
			_, _ = w.Write([]byte(`{"ok":true}`))
		}
	}))
	t.Cleanup(server.Close)

	var delays []time.Duration
	var target struct {
		OK bool `json:"ok"`
	}
	require.NoError(t, retryEnricher(server.URL, &delays).getJSON(context.Background(), server.URL, url.Values{}, &target))
	require.True(t, target.OK)
	require.Equal(t, 3, requests)
	// First the server's Retry-After, then the doubled backoff.
	require.Equal(t, []time.Duration{2 * time.Second, 2 * time.Second}, delays)
}

func TestWikiEnricher_DoesNotRetryClientErrors(t *testing.T) {
	t.Parallel()

	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.WriteHeader(http.StatusBadRequest)
	}))
	t.Cleanup(server.Close)

	var delays []time.Duration
	err := retryEnricher(server.URL, &delays).getJSON(context.Background(), server.URL, url.Values{}, &struct{}{})
	require.ErrorContains(t, err, "unexpected status 400")
	require.Equal(t, 1, requests)
	require.Empty(t, delays)
}

func TestWikiEnricher_GivesUpAfterMaxAttempts(t *testing.T) {
	t.Parallel()

	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	var delays []time.Duration
	enricher := retryEnricher(server.URL, &delays)
	enricher.MaxAttempts = 2
	err := enricher.getJSON(context.Background(), server.URL, url.Values{}, &struct{}{})
	require.ErrorContains(t, err, "unexpected status 500")
	require.Equal(t, 2, requests)
	require.Len(t, delays, 1)
}

func TestWikiEnricher_DoesNotRetryMalformedResponses(t *testing.T) {
	t.Parallel()

	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		_, _ = w.Write([]byte(`{"broken"`))
	}))
	t.Cleanup(server.Close)

	var delays []time.Duration
	err := retryEnricher(server.URL, &delays).getJSON(context.Background(), server.URL, url.Values{}, &struct{}{})
	require.ErrorContains(t, err, "decode response")
	require.Equal(t, 1, requests)
	require.Empty(t, delays)
}

func TestWikiEnricher_RetriesNetworkErrors(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	endpoint := server.URL
	server.Close()

	var delays []time.Duration
	enricher := retryEnricher(endpoint, &delays)
	enricher.MaxAttempts = 2
	err := enricher.getJSON(context.Background(), endpoint, url.Values{}, &struct{}{})
	require.Error(t, err)
	require.Len(t, delays, 1)
}

func TestWikiEnricher_StopsRetryingWhenTheContextIsCanceled(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	enricher := &WikiEnricher{
		WikipediaAPI: func(string) string { return server.URL },
		WikidataAPI:  server.URL,
		sleep: func(context.Context, time.Duration) error {
			return context.Canceled
		},
	}
	err := enricher.getJSON(context.Background(), server.URL, url.Values{}, &struct{}{})
	require.ErrorIs(t, err, context.Canceled)
}

func TestWikiEnricher_EmptyAPIResultsLeaveElementsUntouched(t *testing.T) {
	t.Parallel()

	api := newWikiTestAPI(t)
	elements := []overpassElement{
		{Type: "node", ID: 1, Tags: map[string]string{"wikipedia": "ru:Несуществующая статья"}},
	}
	require.NoError(t, api.enricher().Enrich(context.Background(), elements))
	require.Equal(t, map[string]string{"wikipedia": "ru:Несуществующая статья"}, elements[0].Tags)
}

func TestWikiEnricher_TimeoutIsReported(t *testing.T) {
	t.Parallel()

	block := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-block:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(block) })

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	var delays []time.Duration
	enricher := retryEnricher(server.URL, &delays)
	err := enricher.getJSON(ctx, server.URL, url.Values{}, &struct{}{})
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Empty(t, delays, "a canceled context must not be retried")
}
