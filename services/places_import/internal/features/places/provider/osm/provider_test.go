package places_osm_provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

func TestProvider_FetchMapsCandidates(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		overpassJSON(t, w, `{"elements":[
			{"type":"node","id":10,"lat":56.3,"lon":44.0,"timestamp":"2026-05-01T10:00:00Z","tags":{"name":"Музей","tourism":"museum"}},
			{"type":"node","id":11,"lat":56.3,"lon":44.0,"tags":{"name":"Магазин","shop":"supermarket"}}
		]}`)
	}))
	t.Cleanup(server.Close)

	provider := NewProvider(newTestOverpassClient(server.URL))

	candidates, err := provider.Fetch(context.Background(), domain.City{Name: "Nizhny Novgorod", BBox: "56.18,43.75,56.42,44.25"})

	require.NoError(t, err)
	require.Len(t, candidates, 1)
	candidate := candidates[0]
	assert.Equal(t, ProviderName, candidate.Source.Provider)
	assert.Equal(t, "node", candidate.Source.ExternalType)
	assert.EqualValues(t, 10, candidate.Source.ExternalID)
	assert.Equal(t, "https://www.openstreetmap.org/node/10", candidate.Source.SourceURL)
	assert.Equal(t, time.Date(2026, time.May, 1, 10, 0, 0, 0, time.UTC), candidate.Source.SourceUpdatedAt)
	assert.Equal(t, "Музей", candidate.Place.Name)
	assert.Equal(t, 2, provider.Fetched())
	// Seen includes the element that did not map onto a candidate.
	assert.Equal(t, []domain.SourceID{{Type: "node", ID: 10}, {Type: "node", ID: 11}}, provider.Seen())
}

func TestProvider_PropagatesFetchErrors(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	t.Cleanup(server.Close)

	provider := NewProvider(newTestOverpassClient(server.URL))

	_, err := provider.Fetch(context.Background(), domain.City{Name: "Nizhny Novgorod", BBox: "56.18,43.75,56.42,44.25"})

	require.ErrorIs(t, err, ErrOverpassUnavailable)
}

func TestProvider_PartialOverpassResponseFails(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		overpassJSON(t, w, `{"remark":"runtime error: Query timed out in query:","elements":[
			{"type":"node","id":10,"lat":56.3,"lon":44.0,"tags":{"name":"Музей","tourism":"museum"}}
		]}`)
	}))
	t.Cleanup(server.Close)

	provider := NewProvider(newTestOverpassClient(server.URL))

	_, err := provider.Fetch(context.Background(), domain.City{Name: "Nizhny Novgorod", BBox: "56.18,43.75,56.42,44.25"})

	// A partial answer must never look like a complete fetch: the importer
	// would deactivate every place the truncated response omits.
	require.ErrorIs(t, err, ErrOverpassIncomplete)
	assert.Empty(t, provider.Seen())
}

func TestProvider_UsesTheClockForAMissingTimestamp(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		overpassJSON(t, w, `{"elements":[
			{"type":"node","id":10,"lat":56.3,"lon":44.0,"tags":{"name":"Музей","tourism":"museum"}}
		]}`)
	}))
	t.Cleanup(server.Close)

	now := time.Date(2026, time.December, 17, 9, 30, 0, 0, time.UTC)
	provider := NewProvider(newTestOverpassClient(server.URL))
	provider.Now = func() time.Time { return now }

	candidates, err := provider.Fetch(context.Background(), domain.City{Name: "Nizhny Novgorod", BBox: "56.18,43.75,56.42,44.25"})

	require.NoError(t, err)
	require.Len(t, candidates, 1)
	assert.Equal(t, now, candidates[0].Source.SourceUpdatedAt)
}

func TestProvider_DiagnosticsExplainDroppedElements(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		overpassJSON(t, w, `{"elements":[
			{"type":"node","id":10,"lat":56.3,"lon":44.0,"tags":{"name":"Музей","tourism":"museum"}},
			{"type":"node","id":11,"lat":56.3,"lon":44.0,"tags":{"name":"Магазин","shop":"supermarket"}},
			{"type":"node","id":12,"lat":56.3,"lon":44.0,"tags":{"name":"Гостиница","tourism":"hotel"}},
			{"type":"node","id":13,"lat":56.3,"lon":44.0,"tags":{"name":"Кафе","amenity":"cafe","disused:amenity":"cafe"}},
			{"type":"node","id":14,"lat":56.3,"lon":44.0,"tags":{"tourism":"museum"}}
		]}`)
	}))
	t.Cleanup(server.Close)

	provider := NewProvider(newTestOverpassClient(server.URL))

	candidates, err := provider.Fetch(context.Background(), domain.City{Name: "Nizhny Novgorod", BBox: "56.18,43.75,56.42,44.25"})

	require.NoError(t, err)
	require.Len(t, candidates, 1)
	assert.Equal(t, []domain.Diagnostic{
		{Reason: "no matching category", Count: 2},
		{Reason: "closed or disused upstream", Count: 1},
		{Reason: "missing name", Count: 1},
		{Reason: "unknown tourism=hotel", Count: 1},
	}, provider.Diagnostics())
}

func TestBuildQuery(t *testing.T) {
	t.Parallel()

	query := BuildQuery("56.18,43.75,56.42,44.25")

	assert.Contains(t, query, "56.18,43.75,56.42,44.25")
	assert.Contains(t, query, "out meta center;")
	assert.Contains(t, query, `nwr["name"]["tourism"`)
	assert.Contains(t, query, `nwr["name"]["historic"]`)
	assert.Contains(t, query, `nwr["name"]["amenity"`)
	assert.NotContains(t, query, "node[")
	assert.NotContains(t, query, "way[")
	assert.NotContains(t, query, "relation[")
	assert.True(t, strings.HasPrefix(query, "[out:json]"))
}

func TestBuildQuery_CoversEveryTagRule(t *testing.T) {
	t.Parallel()

	query := BuildQuery("1,2,3,4")

	for _, rule := range tagRules {
		if rule.value == "" {
			// historic=* is queried without a value filter.
			assert.Contains(t, query, `["historic"]`)
			continue
		}
		assert.Contains(t, query, rule.value, "rule %s=%s is not queried by BuildQuery", rule.key, rule.value)
	}
}

func TestProvider_UsesTheConfiguredLanguage(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		overpassJSON(t, w, `{"elements":[
			{"type":"node","id":10,"lat":52.5,"lon":13.4,"tags":{"name":"Berliner Museum","name:en":"Berlin Museum","name:ru":"Берлинский музей","tourism":"museum"}}
		]}`)
	}))
	t.Cleanup(server.Close)

	provider := NewProvider(newTestOverpassClient(server.URL))
	provider.Mapper = Mapper{Language: "en", Currency: "EUR"}

	candidates, err := provider.Fetch(context.Background(), domain.City{Name: "Berlin", BBox: "52.4,13.3,52.6,13.5"})

	require.NoError(t, err)
	require.Len(t, candidates, 1)
	assert.Equal(t, "Berlin Museum", candidates[0].Place.Name)
	assert.Equal(t, "Museum in Berlin.", candidates[0].Place.Description)
}
