package places_osm_provider

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// pbfTestProvider returns a provider over the given fixture nodes.
func pbfTestProvider(t *testing.T, nodes []fixtureNode) *PBFProvider {
	t.Helper()
	file := writePBF(t, nodes)
	return &PBFProvider{
		Open: func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(file)), nil },
		Now:  func() time.Time { return time.Date(2026, time.May, 1, 10, 0, 0, 0, time.UTC) },
	}
}

func TestPBFProvider_StreamsMappedNodes(t *testing.T) {
	t.Parallel()

	provider := pbfTestProvider(t, []fixtureNode{
		{id: 1, lat: 56.3269, lon: 44.0059, tags: map[string]string{"name": "Кремль", "tourism": "museum", "opening_hours": "Mo-Fr 09:00-18:00"}},
		{id: 2, lat: 56.30, lon: 44.00, tags: map[string]string{"name": "Парк", "leisure": "park"}},
		{id: 3, lat: 56.31, lon: 44.01, tags: map[string]string{"tourism": "museum"}},
	})

	var candidates []domain.Candidate
	require.NoError(t, provider.Stream(context.Background(), domain.City{Name: "Нижний Новгород"}, func(candidate domain.Candidate) error {
		candidates = append(candidates, candidate)
		return nil
	}))

	require.Len(t, candidates, 2)
	require.Equal(t, "Кремль", candidates[0].Place.Name)
	require.Equal(t, ProviderName, candidates[0].Source.Provider)
	require.Equal(t, "node", candidates[0].Source.ExternalType)
	require.EqualValues(t, 1, candidates[0].Source.ExternalID)
	require.Equal(t, "https://www.openstreetmap.org/node/1", candidates[0].Source.SourceURL)
	require.Equal(t, domain.OpeningHoursStatusKnown, candidates[0].Place.OpeningHoursStatus)
	require.Equal(t, "Парк", candidates[1].Place.Name)

	require.Equal(t, 3, provider.Fetched())
	diagnostics := map[string]int{}
	for _, diagnostic := range provider.Diagnostics() {
		diagnostics[diagnostic.Reason] = diagnostic.Count
	}
	require.Equal(t, 1, diagnostics["missing name"])
}

func TestPBFProvider_FiltersByBBox(t *testing.T) {
	t.Parallel()

	provider := pbfTestProvider(t, []fixtureNode{
		{id: 1, lat: 56.32, lon: 44.00, tags: map[string]string{"name": "Внутри", "tourism": "museum"}},
		{id: 2, lat: 55.00, lon: 44.00, tags: map[string]string{"name": "Снаружи", "tourism": "museum"}},
	})
	filter := domain.BBox{South: 56.0, West: 43.0, North: 57.0, East: 45.0}
	provider.Filter = &filter

	var names []string
	require.NoError(t, provider.Stream(context.Background(), domain.City{Name: "Нижний Новгород"}, func(candidate domain.Candidate) error {
		names = append(names, candidate.Place.Name)
		return nil
	}))

	require.Equal(t, []string{"Внутри"}, names)
	require.Equal(t, 2, provider.Fetched())
	require.Contains(t, provider.Diagnostics(), domain.Diagnostic{Reason: dropReasonOutsideBBox, Count: 1})
}

func TestPBFProvider_ReportsSkippedWays(t *testing.T) {
	t.Parallel()

	var file bytes.Buffer
	writePBFBlock(t, &file, "OSMHeader", pbBytesField(nil, 4, []byte("OsmSchema-V0.6")))
	group := pbBytesField(nil, 3, pbVarintField(nil, 1, 7))
	writePBFBlock(t, &file, "OSMData", pbBytesField(nil, 2, group))

	provider := &PBFProvider{Open: func() (io.ReadCloser, error) { return io.NopCloser(&file), nil }}
	require.NoError(t, provider.Stream(context.Background(), domain.City{Name: "Нижний Новгород"}, func(domain.Candidate) error { return nil }))
	require.Contains(t, provider.Diagnostics(), domain.Diagnostic{Reason: dropReasonSkippedWays, Count: 1})
}

func TestPBFProvider_UsesTheConfiguredLanguage(t *testing.T) {
	t.Parallel()

	provider := pbfTestProvider(t, []fixtureNode{
		{id: 1, lat: 52.5, lon: 13.4, tags: map[string]string{
			"name": "Berliner Museum", "name:en": "Berlin Museum", "tourism": "museum",
		}},
	})
	provider.Mapper = Mapper{Language: "en"}

	var names []string
	require.NoError(t, provider.Stream(context.Background(), domain.City{Name: "Berlin"}, func(candidate domain.Candidate) error {
		names = append(names, candidate.Place.Name)
		return nil
	}))

	require.Equal(t, []string{"Berlin Museum"}, names)
}

func TestPBFProvider_FetchDrainsTheStream(t *testing.T) {
	t.Parallel()

	provider := pbfTestProvider(t, []fixtureNode{
		{id: 1, lat: 56.32, lon: 44.00, tags: map[string]string{"name": "Музей", "tourism": "museum"}},
	})
	candidates, err := provider.Fetch(context.Background(), domain.City{Name: "Нижний Новгород"})
	require.NoError(t, err)
	require.Len(t, candidates, 1)
}

func TestPBFProvider_RequiresOpener(t *testing.T) {
	t.Parallel()

	err := (&PBFProvider{}).Stream(context.Background(), domain.City{Name: "Нижний Новгород"}, func(domain.Candidate) error { return nil })
	require.Error(t, err)
}

func TestPBFProvider_PropagatesYieldAndOpenErrors(t *testing.T) {
	t.Parallel()

	provider := pbfTestProvider(t, []fixtureNode{
		{id: 1, lat: 56.32, lon: 44.00, tags: map[string]string{"name": "Музей", "tourism": "museum"}},
	})
	stop := errors.New("stop")
	err := provider.Stream(context.Background(), domain.City{Name: "Нижний Новгород"}, func(domain.Candidate) error { return stop })
	require.ErrorIs(t, err, stop)

	openErr := errors.New("open failed")
	broken := &PBFProvider{Open: func() (io.ReadCloser, error) { return nil, openErr }}
	err = broken.Stream(context.Background(), domain.City{Name: "Нижний Новгород"}, func(domain.Candidate) error { return nil })
	require.ErrorIs(t, err, openErr)
}
