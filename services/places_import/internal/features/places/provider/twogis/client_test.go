package places_twogis_provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestClient returns a client against a test server with a single attempt.
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client := NewClient("test-key")
	client.BaseURL = server.URL
	client.Attempts = 1
	return client
}

func TestClient_CityIDResolvesTheCityAtTheCoordinates(t *testing.T) {
	t.Parallel()

	var query map[string][]string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.Query()
		_, _ = w.Write([]byte(`{"meta":{"code":200},"result":{"items":[{"id":"114"}]}}`))
	})

	id, err := client.CityID(context.Background(), 56.32, 44.0)

	require.NoError(t, err)
	assert.Equal(t, int64(114), id)
	assert.Equal(t, "44", query["lon"][0])
	assert.Equal(t, "56.32", query["lat"][0])
	assert.Equal(t, "adm_div.city", query["type"][0])
	assert.Equal(t, "test-key", query["key"][0])
	assert.Equal(t, "ru_RU", query["locale"][0])
}

func TestClient_CityIDReportsAMissingCity(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"meta":{"code":200},"result":{"items":[]}}`))
	})

	_, err := client.CityID(context.Background(), 0, 0)

	assert.ErrorIs(t, err, ErrCityNotFound)
}

func TestClient_SearchAllReadsEveryPage(t *testing.T) {
	t.Parallel()

	pages := make([]int, 0, 3)
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		pages = append(pages, page)
		_, _ = w.Write([]byte(`{"meta":{"code":200},"result":{"total":120,"items":[{"id":"1"}]}}`))
	})

	items, err := client.SearchAll(context.Background(), "музей", 114)

	require.NoError(t, err)
	assert.Len(t, items, 3)
	assert.Equal(t, []int{1, 2, 3}, pages)
}

func TestClient_ReportsAnAPIError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"meta":{"code":403,"error":{"message":"API key is invalid","type":"forbidden"}},"result":{}}`))
	})

	_, _, err := client.Search(context.Background(), "музей", 114, 1)

	require.Error(t, err)
	require.ErrorIs(t, err, ErrAPIResponse)
	assert.Contains(t, err.Error(), "API key is invalid")
}

func TestClient_RetriesAfterRateLimit(t *testing.T) {
	t.Parallel()

	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"meta":{"code":200},"result":{"items":[{"id":"114"}]}}`))
	}))
	t.Cleanup(server.Close)

	client := NewClient("test-key")
	client.BaseURL = server.URL
	client.sleep = func(context.Context, time.Duration) error { return nil }

	id, err := client.CityID(context.Background(), 56.32, 44.0)

	require.NoError(t, err)
	assert.Equal(t, int64(114), id)
	assert.Equal(t, 2, calls)
}

func TestClient_DoesNotRetryAClientError(t *testing.T) {
	t.Parallel()

	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(http.StatusBadRequest)
	}))
	t.Cleanup(server.Close)

	client := NewClient("test-key")
	client.BaseURL = server.URL
	client.sleep = func(context.Context, time.Duration) error { return nil }

	_, err := client.CityID(context.Background(), 56.32, 44.0)

	require.Error(t, err)
	assert.Equal(t, 1, calls)
}

func TestClient_RequestErrorsDoNotLeakTheAPIKey(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	baseURL := server.URL
	server.Close()

	client := NewClient("super-secret-key")
	client.BaseURL = baseURL
	client.Attempts = 1

	_, err := client.CityID(context.Background(), 56.32, 44.0)

	require.Error(t, err)
	assert.NotContains(t, err.Error(), "super-secret-key")
	assert.NotContains(t, err.Error(), "key=")
}
