package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
	places_atp_provider "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/provider/alltheplaces"
	places_osm_provider "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/provider/osm"
	places_twogis_provider "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/provider/twogis"
	places_service "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/service"
)

func TestParseOptions_Defaults(t *testing.T) {
	t.Setenv("TWOGIS_API_KEY", "")

	opts, err := parseOptions(nil)

	require.NoError(t, err)
	assert.Equal(t, places_service.DefaultCity, opts.City)
	assert.Equal(t, "osm", opts.ProviderName)
	assert.Equal(t, defaultPlaceLanguage, opts.Language)
	assert.Equal(t, defaultPlaceCurrency, opts.Currency)
	assert.Equal(t, "7", opts.PhoneCountryCode)
	assert.Empty(t, opts.ATPPath)
	assert.Empty(t, opts.PBFPath)
	assert.True(t, opts.Wikipedia)
	assert.True(t, opts.Refresh)
	assert.False(t, opts.DryRun)
	assert.Zero(t, opts.Limit)
	assert.Zero(t, opts.BatchSize)
	assert.Zero(t, opts.Schedule)
}

func TestParseOptions_Overrides(t *testing.T) {
	opts, err := parseOptions([]string{
		"-city", "Berlin",
		"-language", "local",
		"-currency", "EUR",
		"-phone-country-code", "1",
		"-dry-run",
		"-limit", "5",
		"-provider", "all",
		"-batch", "7",
		"-schedule", "6h",
		"-refresh=false",
		"-wikipedia=false",
		"-bbox", "52.4,13.3,52.6,13.5",
		"-twogis-key", "key",
		"-twogis-queries", "музей,парк",
		"-overpass", "https://overpass.example/api",
		"-cleanup-since", "2026-12-20T00:00:00Z",
		"-cleanup-apply",
		"-pbf", "/tmp/places.osm.pbf",
		"-atp", "/tmp/places.geojson",
	})

	require.NoError(t, err)
	assert.Equal(t, "Berlin", opts.City)
	assert.Equal(t, "local", opts.Language)
	assert.Equal(t, "EUR", opts.Currency)
	assert.Equal(t, "1", opts.PhoneCountryCode)
	assert.True(t, opts.DryRun)
	assert.Equal(t, 5, opts.Limit)
	assert.Equal(t, "all", opts.ProviderName)
	assert.Equal(t, 7, opts.BatchSize)
	assert.Equal(t, 6*time.Hour, opts.Schedule)
	assert.False(t, opts.Refresh)
	assert.False(t, opts.Wikipedia)
	assert.Equal(t, "52.4,13.3,52.6,13.5", opts.BBox)
	assert.Equal(t, "key", opts.TwoGISKey)
	assert.Equal(t, "музей,парк", opts.TwoGISQueries)
	assert.Equal(t, "https://overpass.example/api", opts.OverpassURLs)
	assert.Equal(t, "2026-12-20T00:00:00Z", opts.CleanupSince)
	assert.True(t, opts.CleanupApply)
	assert.Equal(t, "/tmp/places.osm.pbf", opts.PBFPath)
	assert.Equal(t, "/tmp/places.geojson", opts.ATPPath)
}

func TestParseOptions_HelpAndErrors(t *testing.T) {
	_, err := parseOptions([]string{"-h"})
	require.ErrorIs(t, err, flag.ErrHelp)

	_, err = parseOptions([]string{"-unknown"})
	require.Error(t, err)
}

func TestWikiLanguage(t *testing.T) {
	assert.Equal(t, "ru", wikiLanguage(""))
	assert.Equal(t, "ru", wikiLanguage("ru"))
	assert.Equal(t, "en", wikiLanguage("local"))
	assert.Equal(t, "de", wikiLanguage(" DE "))
}

func TestImportPasses_OSM(t *testing.T) {
	passes, err := importPasses(cliOptions{
		ProviderName:     "osm",
		Language:         "en",
		Currency:         "EUR",
		PhoneCountryCode: "1",
		Wikipedia:        true,
	})

	require.NoError(t, err)
	require.Len(t, passes, 1)
	assert.Equal(t, "osm", passes[0].name)
	assert.False(t, passes[0].skipPrune)
	provider, ok := passes[0].provider.(*places_osm_provider.Provider)
	require.True(t, ok)
	assert.Equal(t, places_osm_provider.Mapper{Language: "en", Currency: "EUR", PhoneCountryCode: "1"}, provider.Mapper)
	require.NotNil(t, provider.Wikipedia)
	assert.Equal(t, "en", provider.Wikipedia.DefaultLanguage)
}

func TestImportPasses_OSMWithoutWikipedia(t *testing.T) {
	passes, err := importPasses(cliOptions{ProviderName: "osm", Wikipedia: false})

	require.NoError(t, err)
	require.Len(t, passes, 1)
	provider, ok := passes[0].provider.(*places_osm_provider.Provider)
	require.True(t, ok)
	assert.Nil(t, provider.Wikipedia)
}

func TestImportPasses_PBF(t *testing.T) {
	passes, err := importPasses(cliOptions{
		ProviderName:     "osm",
		PBFPath:          "/tmp/places.osm.pbf",
		BBox:             "52.4,13.3,52.6,13.5",
		Language:         "local",
		PhoneCountryCode: "49",
		Wikipedia:        true,
	})

	require.NoError(t, err)
	require.Len(t, passes, 1)
	assert.Equal(t, "osm-pbf", passes[0].name)
	assert.True(t, passes[0].skipPrune)
	provider, ok := passes[0].provider.(*places_osm_provider.PBFProvider)
	require.True(t, ok)
	assert.Equal(t, places_osm_provider.Mapper{Language: "local", PhoneCountryCode: "49"}, provider.Mapper)
	require.NotNil(t, provider.Filter)
	assert.InDelta(t, 52.4, provider.Filter.South, 1e-9)
	require.NotNil(t, provider.Wikipedia)
	assert.Equal(t, "en", provider.Wikipedia.DefaultLanguage)
}

func TestImportPasses_RejectsAnInvalidPBFBBox(t *testing.T) {
	_, err := importPasses(cliOptions{ProviderName: "osm", PBFPath: "/tmp/places.osm.pbf", BBox: "1,2"})

	require.ErrorIs(t, err, core_errors.ErrInvalidBBox)
}

func TestImportPasses_AllThePlaces(t *testing.T) {
	passes, err := importPasses(cliOptions{
		ProviderName:     "osm",
		ATPPath:          "/tmp/places.geojson",
		BBox:             "52.4,13.3,52.6,13.5",
		Language:         "en",
		Currency:         "EUR",
		PhoneCountryCode: "49",
	})

	require.NoError(t, err)
	require.Len(t, passes, 1)
	assert.Equal(t, "alltheplaces", passes[0].name)
	assert.True(t, passes[0].skipPrune)
	provider, ok := passes[0].provider.(*places_atp_provider.Provider)
	require.True(t, ok)
	assert.Equal(t, places_osm_provider.Mapper{
		Language: "en", Currency: "EUR", PhoneCountryCode: "49",
	}, provider.Mapper)
	require.NotNil(t, provider.Filter)
	assert.InDelta(t, 52.4, provider.Filter.South, 1e-9)
}

func TestImportPasses_RejectsAnInvalidATPBox(t *testing.T) {
	_, err := importPasses(cliOptions{ProviderName: "osm", ATPPath: "/tmp/places.geojson", BBox: "not,a,bbox"})

	require.ErrorIs(t, err, core_errors.ErrInvalidBBox)
}

func TestImportPasses_RejectsConflictingSources(t *testing.T) {
	_, err := importPasses(cliOptions{
		ProviderName: "osm",
		PBFPath:      "/tmp/places.osm.pbf",
		ATPPath:      "/tmp/places.geojson",
	})
	require.ErrorIs(t, err, errConflictingSources)

	_, err = importPasses(cliOptions{
		ProviderName: "2gis",
		ATPPath:      "/tmp/places.geojson",
		TwoGISKey:    "key",
	})
	require.ErrorIs(t, err, errATPCannotBeTwoGIS)
}

func TestImportPasses_TwoGIS(t *testing.T) {
	_, err := importPasses(cliOptions{ProviderName: "2gis"})
	require.ErrorIs(t, err, errTwoGISKeyRequired)

	passes, err := importPasses(cliOptions{ProviderName: "2gis", TwoGISKey: "key", TwoGISQueries: "музей, парк"})
	require.NoError(t, err)
	require.Len(t, passes, 1)
	assert.Equal(t, "2gis", passes[0].name)
	assert.True(t, passes[0].enrich)
	assert.True(t, passes[0].skipPrune)
	provider, ok := passes[0].provider.(*places_twogis_provider.Provider)
	require.True(t, ok)
	assert.Equal(t, []string{"музей", "парк"}, provider.Queries)
}

func TestImportPasses_AllRunsOSMThenTwoGIS(t *testing.T) {
	_, err := importPasses(cliOptions{ProviderName: "all"})
	require.ErrorIs(t, err, errTwoGISKeyRequired)

	passes, err := importPasses(cliOptions{ProviderName: "all", TwoGISKey: "key"})

	require.NoError(t, err)
	require.Len(t, passes, 2)
	assert.Equal(t, "osm", passes[0].name)
	assert.Equal(t, "2gis", passes[1].name)
}

func TestImportPasses_PBFWithTwoGISIsRejected(t *testing.T) {
	_, err := importPasses(cliOptions{ProviderName: "2gis", PBFPath: "/tmp/places.osm.pbf", TwoGISKey: "key"})

	require.ErrorIs(t, err, errPBFIsOSMOnly)
}

func TestImportPasses_RejectsAnUnknownProvider(t *testing.T) {
	_, err := importPasses(cliOptions{ProviderName: "google"})

	require.ErrorIs(t, err, errUnknownProvider)
	assert.Contains(t, err.Error(), `"google"`)
}

func TestSplitQueries(t *testing.T) {
	assert.Equal(t, []string{"музей", "парк"}, splitQueries(" музей , ,парк "))
	assert.Empty(t, splitQueries(""))
}

func TestAddStats(t *testing.T) {
	total := places_service.Stats{Fetched: 1, FailureSamples: []string{"a"}}
	stats := places_service.Stats{
		Fetched: 2, Mapped: 3, Inserted: 4, Updated: 5, Skipped: 6, Failed: 7, Deactivated: 8,
		FailureSamples: []string{"b"},
		Diagnostics:    []domain.Diagnostic{{Reason: "x", Count: 1}},
	}

	addStats(&total, stats)

	assert.Equal(t, places_service.Stats{
		Fetched: 3, Mapped: 3, Inserted: 4, Updated: 5, Skipped: 6, Failed: 7, Deactivated: 8,
		FailureSamples: []string{"a", "b"},
		Diagnostics:    []domain.Diagnostic{{Reason: "x", Count: 1}},
	}, total)
}

func TestLogStats_PrintsCountersAndCapsDiagnostics(t *testing.T) {
	var buffer bytes.Buffer
	previousWriter, previousFlags := log.Writer(), log.Flags()
	log.SetOutput(&buffer)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(previousWriter)
		log.SetFlags(previousFlags)
	})

	stats := places_service.Stats{
		Fetched: 10, Mapped: 9, Inserted: 8, Updated: 1, Skipped: 2, Failed: 1, Deactivated: 3,
		FailureSamples: []string{"boom"},
	}
	for index := range 20 {
		stats.Diagnostics = append(stats.Diagnostics, domain.Diagnostic{
			Reason: fmt.Sprintf("reason-%02d", index),
			Count:  index + 1,
		})
	}

	logStats(stats, 1500*time.Millisecond)

	output := buffer.String()
	assert.Contains(t, output, "fetched=10 mapped=9 inserted=8 updated=1 skipped=2 failed=1 deactivated=3 elapsed=1.5s")
	assert.Contains(t, output, "failure: boom")
	assert.Contains(t, output, "diagnostic: reason-00 x1")
	assert.Contains(t, output, "diagnostic: reason-14 x15")
	assert.Contains(t, output, "diagnostic: 5 more not shown")
	assert.NotContains(t, output, "reason-15")
}

func TestCleanup_RejectsAnInvalidTimestampBeforeTheDatabase(t *testing.T) {
	err := cleanup(context.Background(), nil, 0, "not-a-time", false)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse -cleanup-since")
}

func TestCleanup_RequiresTheDatabase(t *testing.T) {
	err := cleanup(context.Background(), nil, 0, "2026-12-20T00:00:00Z", false)

	require.ErrorIs(t, err, errCleanupNeedsDatabase)
}

func TestNewImporter_DryRunHasNoRepository(t *testing.T) {
	provider := places_osm_provider.NewProvider(nil)

	importer := newImporter(nil, 0, provider)

	assert.Nil(t, importer.Repository)
	assert.Same(t, provider, importer.Provider)
	assert.NotNil(t, importer.Geocoder)
}

func TestImportPasses_OverpassMirrorsAreSplit(t *testing.T) {
	passes, err := importPasses(cliOptions{
		ProviderName: "osm",
		OverpassURLs: "https://a.example/api, https://b.example/api",
	})

	require.NoError(t, err)
	require.Len(t, passes, 1)
	provider, ok := passes[0].provider.(*places_osm_provider.Provider)
	require.True(t, ok)
	assert.Equal(t, []string{"https://a.example/api", "https://b.example/api"}, provider.Overpass.Mirrors)
}
