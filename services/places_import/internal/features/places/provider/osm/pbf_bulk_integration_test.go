//go:build integration

package places_osm_provider

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	places_postgres_repository "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/repository/postgres"
	places_service "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/service"
	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/testutils"
)

// TestBulkImport_IsIdempotent imports the same PBF fixture three times into a
// fresh database: the first run inserts, the second only skips, and the third
// (with refresh) only updates. No run may create a new row.
func TestBulkImport_IsIdempotent(t *testing.T) {
	pool := testutils.SetupPostgres(t)
	repository := places_postgres_repository.New(pool)
	ctx := context.Background()

	edited := time.Date(2024, time.May, 1, 12, 0, 0, 0, time.UTC)
	file := writePBF(t, []fixtureNode{
		{id: 101, lat: 56.3269, lon: 44.0059, timestamp: edited, tags: map[string]string{
			"name": "ПБФ Музей", "tourism": "museum", "opening_hours": "Mo-Fr 09:00-18:00",
		}},
		{id: 102, lat: 56.30, lon: 44.00, tags: map[string]string{"name": "ПБФ Парк", "leisure": "park"}},
	})
	provider := &PBFProvider{
		Open: func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(file)), nil },
		Now:  func() time.Time { return edited },
	}
	importer := places_service.New(repository, provider, nil)
	options := places_service.Options{
		City:      "Nizhny Novgorod",
		BBox:      "56.0,43.0,57.0,45.0",
		BatchSize: 2,
	}

	countRows := func() (int, int) {
		t.Helper()
		var places, sources int
		require.NoError(t, pool.QueryRow(ctx,
			`SELECT COUNT(*) FROM route_generator.places WHERE name LIKE 'ПБФ %'`).Scan(&places))
		require.NoError(t, pool.QueryRow(ctx,
			`SELECT COUNT(*) FROM route_generator.place_sources WHERE external_id IN (101, 102)`).Scan(&sources))
		return places, sources
	}

	first, err := importer.Run(ctx, options)
	require.NoError(t, err)
	require.Equal(t, 2, first.Inserted)
	places, sources := countRows()
	require.Equal(t, 2, places)
	require.Equal(t, 2, sources)

	second, err := importer.Run(ctx, options)
	require.NoError(t, err)
	require.Zero(t, second.Inserted)
	require.Equal(t, 2, second.Skipped)
	places, sources = countRows()
	require.Equal(t, 2, places)
	require.Equal(t, 2, sources)

	options.Refresh = true
	third, err := importer.Run(ctx, options)
	require.NoError(t, err)
	require.Zero(t, third.Inserted)
	require.Equal(t, 2, third.Updated)
	places, sources = countRows()
	require.Equal(t, 2, places)
	require.Equal(t, 2, sources)
}
