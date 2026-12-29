package places_atp_provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
	places_osm_provider "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/provider/osm"
)

// fixedNow is the clock used by provider tests.
var fixedNow = time.Date(2026, time.May, 1, 10, 0, 0, 0, time.UTC)

// feature builds one GeoJSON feature with a Point geometry.
func geojsonFeature(id string, properties map[string]any, longitude, latitude float64) map[string]any {
	return map[string]any{
		"type":       "Feature",
		"id":         id,
		"properties": properties,
		"geometry":   map[string]any{"type": "Point", "coordinates": []float64{longitude, latitude}},
	}
}

// encodeCollection serializes features as a GeoJSON FeatureCollection.
func encodeCollection(t *testing.T, features ...map[string]any) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{
		"type":     "FeatureCollection",
		"features": features,
	})
	require.NoError(t, err)
	return data
}

// providerFor returns a provider over the serialized features.
func providerFor(t *testing.T, data []byte) *Provider {
	t.Helper()
	return &Provider{
		Open: func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(data)), nil },
		Now:  func() time.Time { return fixedNow },
	}
}

func TestProvider_FetchMapsFeatures(t *testing.T) {
	t.Parallel()

	data := encodeCollection(t,
		geojsonFeature("museum-1", map[string]any{
			"name":                 "Berlin Museum",
			"name:ru":              "Берлинский музей",
			"tourism":              "museum",
			"opening_hours":        "Mo-Fr 10:00-18:00",
			"@addr:street_address": "Museumsstraße 1,",
			"addr:city":            "Berlin",
			"website":              "https://museum.example",
			"phone":                "030 12345678",
		}, 13.4, 52.5),
		geojsonFeature("cafe-1", map[string]any{
			"name":        "Cafe",
			"amenity":     "cafe",
			"@source_uri": "https://cafe.example/places",
		}, 13.41, 52.51),
		geojsonFeature("park-1", map[string]any{
			"name":          "Tiergarten",
			"leisure":       "park",
			"opening_hours": "24/7",
		}, 13.36, 52.514),
		geojsonFeature("shop-1", map[string]any{"name": "Supermarket", "shop": "supermarket"}, 13.4, 52.5),
		geojsonFeature("", map[string]any{"name": "No ID", "tourism": "museum"}, 13.4, 52.5),
		geojsonFeature("no-geom", map[string]any{"name": "No Geometry", "tourism": "museum"}, 13.4, 52.5),
		geojsonFeature("no-name", map[string]any{"tourism": "museum"}, 13.4, 52.5),
		geojsonFeature("closed-1", map[string]any{
			"name": "Old Museum", "tourism": "museum", "disused:amenity": "museum",
		}, 13.4, 52.5),
	)
	// Drop the geometry of the no-geom feature.
	var raw map[string]any
	require.NoError(t, json.Unmarshal(data, &raw))
	for _, item := range raw["features"].([]any) {
		entry := item.(map[string]any)
		if entry["id"] == "no-geom" {
			entry["geometry"] = nil
		}
	}
	data, err := json.Marshal(raw)
	require.NoError(t, err)

	provider := providerFor(t, data)
	provider.Mapper = places_osm_provider.Mapper{
		Language:         "en",
		Currency:         "EUR",
		PhoneCountryCode: "49",
	}

	candidates, err := provider.Fetch(context.Background(), domain.City{Name: "Berlin"})

	require.NoError(t, err)
	require.Len(t, candidates, 3)
	assert.Equal(t, 8, provider.Fetched())
	assert.Equal(t, []domain.Diagnostic{
		{Reason: "closed or disused upstream", Count: 1},
		{Reason: "missing coordinates", Count: 1},
		{Reason: "missing name", Count: 1},
		{Reason: "missing upstream id", Count: 1},
		{Reason: "no matching category", Count: 1},
	}, provider.Diagnostics())

	museum := candidates[0]
	assert.Equal(t, ProviderName, museum.Source.Provider)
	assert.Equal(t, "feature", museum.Source.ExternalType)
	assert.Positive(t, museum.Source.ExternalID)
	assert.Equal(t, "https://museum.example", museum.Source.SourceURL)
	assert.Equal(t, fixedNow, museum.Source.SourceUpdatedAt)
	assert.Equal(t, "Berlin Museum", museum.Place.Name)
	assert.Equal(t, "Museum in Berlin.", museum.Place.Description)
	assert.Equal(t, "Museumsstraße 1, Berlin", museum.Place.Address)
	require.NotNil(t, museum.Place.Phone)
	assert.Equal(t, "+493012345678", *museum.Place.Phone)
	require.NotNil(t, museum.Place.WebsiteURL)
	assert.Equal(t, "https://museum.example", *museum.Place.WebsiteURL)
	assert.Equal(t, domain.OpeningHoursStatusKnown, museum.Place.OpeningHoursStatus)
	require.Len(t, museum.Place.OpeningHours, 5)
	assert.Equal(t, 1, museum.Place.OpeningHours[0].DayOfWeek)
	assert.Equal(t, 600, *museum.Place.OpeningHours[0].OpensAt)
	assert.Equal(t, 1080, *museum.Place.OpeningHours[0].ClosesAt)

	cafe := candidates[1]
	assert.Equal(t, "https://cafe.example/places", cafe.Source.SourceURL)
	assert.Equal(t, "Berlin", cafe.Place.Address)
	assert.Equal(t, domain.OpeningHoursStatusUnknown, cafe.Place.OpeningHoursStatus)
	assert.Nil(t, cafe.Place.WebsiteURL)

	park := candidates[2]
	assert.Equal(t, "Tiergarten", park.Place.Name)
	assert.Equal(t, "Park in Berlin.", park.Place.Description)
	assert.Equal(t, domain.OpeningHoursStatusKnown, park.Place.OpeningHoursStatus)
	assert.Len(t, park.Place.OpeningHours, 7)
	// No @source_uri and no website: the project website is stored.
	assert.Equal(t, defaultSourceURL, park.Source.SourceURL)
}

func TestProvider_UsesTheZeroMapperAsRussian(t *testing.T) {
	t.Parallel()

	data := encodeCollection(t,
		geojsonFeature("museum-1", map[string]any{
			"name":    "Berlin Museum",
			"name:ru": "Берлинский музей",
			"tourism": "museum",
		}, 13.4, 52.5),
	)
	provider := providerFor(t, data)

	candidates, err := provider.Fetch(context.Background(), domain.City{Name: "Berlin"})

	require.NoError(t, err)
	require.Len(t, candidates, 1)
	assert.Equal(t, "Берлинский музей", candidates[0].Place.Name)
	assert.Equal(t, "Музей в городе Berlin.", candidates[0].Place.Description)
}

func TestProvider_FiltersByBBox(t *testing.T) {
	t.Parallel()

	data := encodeCollection(t,
		geojsonFeature("inside", map[string]any{"name": "Inside", "tourism": "museum"}, 13.4, 52.5),
		geojsonFeature("outside", map[string]any{"name": "Outside", "tourism": "museum"}, 2.35, 48.85),
	)
	provider := providerFor(t, data)
	provider.Filter = &domain.BBox{South: 52.4, West: 13.3, North: 52.6, East: 13.5}

	candidates, err := provider.Fetch(context.Background(), domain.City{Name: "Berlin"})

	require.NoError(t, err)
	require.Len(t, candidates, 1)
	assert.Equal(t, "Inside", candidates[0].Place.Name)
	assert.Equal(t, 2, provider.Fetched())
	assert.Equal(t, []domain.Diagnostic{{Reason: dropReasonOutsideBBox, Count: 1}}, provider.Diagnostics())
}

func TestProvider_ExternalIDIsStable(t *testing.T) {
	t.Parallel()

	first, ok := sourceID("d9bWFhLsLRtombN0CN2nyIJozyY=")
	require.True(t, ok)
	second, ok := sourceID("d9bWFhLsLRtombN0CN2nyIJozyY=")
	require.True(t, ok)
	other, ok := sourceID("other-feature")
	require.True(t, ok)

	assert.Positive(t, first)
	assert.Equal(t, first, second)
	assert.NotEqual(t, first, other)
}

func TestProvider_SeenIsAlwaysNil(t *testing.T) {
	t.Parallel()

	assert.Nil(t, (&Provider{}).Seen())
}

func TestProvider_RequiresAnOpener(t *testing.T) {
	t.Parallel()

	_, err := (&Provider{}).Fetch(context.Background(), domain.City{Name: "Berlin"})
	require.ErrorIs(t, err, ErrNoOpener)
}

func TestProvider_PropagatesOpenAndDecodeErrors(t *testing.T) {
	t.Parallel()

	openErr := errors.New("open failed")
	provider := &Provider{Open: func() (io.ReadCloser, error) { return nil, openErr }}
	_, err := provider.Fetch(context.Background(), domain.City{Name: "Berlin"})
	require.ErrorIs(t, err, openErr)

	broken := providerFor(t, []byte("not json"))
	_, err = broken.Fetch(context.Background(), domain.City{Name: "Berlin"})
	require.Error(t, err)
	assert.ErrorContains(t, err, "decode alltheplaces geojson")
}

func TestProvider_StopsOnCanceledContext(t *testing.T) {
	t.Parallel()

	data := encodeCollection(t,
		geojsonFeature("museum-1", map[string]any{"name": "Museum", "tourism": "museum"}, 13.4, 52.5),
	)
	provider := providerFor(t, data)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := provider.Fetch(ctx, domain.City{Name: "Berlin"})

	require.ErrorIs(t, err, context.Canceled)
}
