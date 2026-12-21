package places_twogis_provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

func TestProvider_FetchAggregatesQueriesAndDeduplicates(t *testing.T) {
	t.Parallel()

	responses := map[string]string{
		"музей": `{"meta":{"code":200},"result":{"total":2,"items":[
			{"id":"1","name":"Музей","type":"attraction","point":{"lat":56.32,"lon":44.0},"rubrics":[{"name":"Музеи"}]},
			{"id":"2","name":"Неизвестное место","type":"attraction","point":{"lat":56.32,"lon":44.0},"rubrics":[{"name":"Магазины"}]}
		]}}`,
		"кафе": `{"meta":{"code":200},"result":{"total":2,"items":[
			{"id":"1","name":"Музей","type":"attraction","point":{"lat":56.32,"lon":44.0},"rubrics":[{"name":"Музеи"}]},
			{"id":"3","name":"Кафе","type":"branch","point":{"lat":56.31,"lon":44.01},"rubrics":[{"name":"Кафе"}]}
		]}}`,
	}

	var cityQuery map[string][]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if query.Get("type") == "adm_div.city" {
			cityQuery = query
			_, _ = w.Write([]byte(`{"meta":{"code":200},"result":{"items":[{"id":"114"}]}}`))
			return
		}
		body, ok := responses[query.Get("q")]
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	client := NewClient("test-key")
	client.BaseURL = server.URL
	provider := NewProvider(client)
	provider.Queries = []string{"музей", "кафе"}
	now := time.Date(2026, time.May, 1, 10, 0, 0, 0, time.UTC)
	provider.Now = func() time.Time { return now }

	candidates, err := provider.Fetch(context.Background(), domain.City{
		Name: "Нижний Новгород",
		BBox: "56.2,43.8,56.4,44.2",
	})

	require.NoError(t, err)
	assert.Equal(t, "56.3", cityQuery["lat"][0])
	assert.Equal(t, "44", cityQuery["lon"][0])
	assert.Equal(t, 3, provider.Fetched())
	assert.Equal(t, []domain.SourceID{
		{Type: "attraction", ID: 1},
		{Type: "attraction", ID: 2},
		{Type: "branch", ID: 3},
	}, provider.Seen())

	require.Len(t, candidates, 2)
	assert.Equal(t, "Музей", candidates[0].Place.Name)
	assert.Equal(t, "2gis", candidates[0].Source.Provider)
	assert.Equal(t, "attraction", candidates[0].Source.ExternalType)
	assert.Equal(t, int64(1), candidates[0].Source.ExternalID)
	assert.Equal(t, "https://2gis.ru/firm/1", candidates[0].Source.SourceURL)
	assert.Equal(t, now, candidates[0].Source.SourceUpdatedAt)
	assert.Equal(t, "Кафе", candidates[1].Place.Name)
	assert.Equal(t, int64(3), candidates[1].Source.ExternalID)
}

func TestProvider_FetchFailsWhenAQueryFails(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("type") == "adm_div.city" {
			_, _ = w.Write([]byte(`{"meta":{"code":200},"result":{"items":[{"id":"114"}]}}`))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	client := NewClient("test-key")
	client.BaseURL = server.URL
	client.Attempts = 1
	provider := NewProvider(client)

	_, err := provider.Fetch(context.Background(), domain.City{
		Name: "Нижний Новгород",
		BBox: "56.2,43.8,56.4,44.2",
	})

	require.Error(t, err)
}

func TestProvider_FetchRejectsAnInvalidBBox(t *testing.T) {
	t.Parallel()

	provider := NewProvider(NewClient("test-key"))

	_, err := provider.Fetch(context.Background(), domain.City{Name: "Нижний Новгород", BBox: "55.0,43.0"})

	require.Error(t, err)
}
