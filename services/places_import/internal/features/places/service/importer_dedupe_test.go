package places_service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// offsetNorth moves a match by meters to the north of the test candidate.
func offsetNorth(match *PlaceMatch, meters float64) *PlaceMatch {
	match.Latitude += meters / 111320.0
	return match
}

// runImporter runs one import with the fake parts.
func runImporter(t *testing.T, importer *Importer) Stats {
	t.Helper()
	stats, err := importer.Run(context.Background(), Options{City: "Нижний Новгород", BBox: testBBox})
	require.NoError(t, err)
	return stats
}

func TestRun_MergesAChangedSourceIdentity(t *testing.T) {
	t.Parallel()

	// The upstream element changed its external id (for example a node was
	// replaced by a way), so FindSource misses: the name and position are the
	// evidence that the stored place is the same one.
	importer, repository, _ := newImporter()
	repository.byNameMatch = &PlaceMatch{PlaceID: 9, Name: "Музей", Latitude: 56.32, Longitude: 44.0}

	stats := runImporter(t, importer)
	require.Equal(t, 1, stats.Updated)
	require.Zero(t, stats.Inserted)
	require.Equal(t, []int64{9}, repository.linkedPlaceIDs)
	require.Empty(t, repository.inserted)
}

func TestRun_DoesNotMergeChainBranches(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.byNameMatch = offsetNorth(&PlaceMatch{PlaceID: 9, Name: "Музей"}, 80)

	stats := runImporter(t, importer)
	require.Equal(t, 1, stats.Inserted)
	require.Zero(t, stats.Updated)
	require.Empty(t, repository.linkedPlaceIDs)
	require.Len(t, repository.inserted, 1)

	require.Equal(t, 1, importer.AmbiguityCount())
	require.Contains(t, importer.Ambiguities()[0].Reason, "same name but")
	require.Equal(t, int64(9), importer.Ambiguities()[0].ExistingPlaceID)
}

func TestRun_DoesNotMergeDistantPlacesSharingAWebsite(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.byWebsiteMatch = offsetNorth(&PlaceMatch{PlaceID: 9, Name: "Другой музей", ByWebsite: true}, 500)

	stats := runImporter(t, importer)
	require.Equal(t, 1, stats.Inserted)
	require.Empty(t, repository.linkedPlaceIDs)
	require.Len(t, repository.inserted, 1)
	require.Nil(t, repository.inserted[0].WebsiteURL, "the shared website must not be duplicated")

	require.Equal(t, 1, importer.AmbiguityCount())
	require.Contains(t, importer.Ambiguities()[0].Reason, "same website")
}

func TestRun_MergesAWebsiteMatchWithTheSameName(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.byWebsiteMatch = offsetNorth(&PlaceMatch{PlaceID: 9, Name: "Музей", ByWebsite: true}, 300)

	stats := runImporter(t, importer)
	require.Equal(t, 1, stats.Updated)
	require.Equal(t, []int64{9}, repository.linkedPlaceIDs)
	require.Zero(t, importer.AmbiguityCount())
}

func TestRun_ReportsWhenNameAndWebsiteDisagree(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.byNameMatch = &PlaceMatch{PlaceID: 9, Name: "Музей", Latitude: 56.32, Longitude: 44.0}
	repository.byWebsiteMatch = offsetNorth(&PlaceMatch{PlaceID: 10, Name: "Другой музей", ByWebsite: true}, 200)

	stats := runImporter(t, importer)
	require.Equal(t, 1, stats.Inserted)
	require.Empty(t, repository.linkedPlaceIDs)
	require.Nil(t, repository.inserted[0].WebsiteURL)

	require.Equal(t, 1, importer.AmbiguityCount())
	require.Contains(t, importer.Ambiguities()[0].Reason, "different places")
}

func TestRun_UpdatesAMovedPlace(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.findSourceResult = &StoredSource{PlaceID: 5, Status: domain.PlaceStatusActive}

	stats, err := importer.Run(context.Background(), Options{City: "Нижний Новгород", BBox: testBBox, Refresh: true})
	require.NoError(t, err)
	require.Equal(t, 1, stats.Updated)
	require.Zero(t, stats.Inserted)
	require.Len(t, repository.updated, 1)
	require.InDelta(t, 56.32, repository.updated[0].Latitude, 1e-9, "the moved coordinates must be rewritten")
	require.InDelta(t, 44.0, repository.updated[0].Longitude, 1e-9)
}

func TestRun_LeavesMatchingAloneWhenNothingMatches(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	stats := runImporter(t, importer)
	require.Equal(t, 1, stats.Inserted)
	require.Zero(t, importer.AmbiguityCount())
	require.Len(t, repository.inserted, 1)
}
