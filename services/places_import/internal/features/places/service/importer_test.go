package places_service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// fakeRepository records the calls of the service and returns canned answers.
type fakeRepository struct {
	findSourceResult *StoredSource
	byNameMatch      *PlaceMatch
	byWebsiteMatch   *PlaceMatch
	findSourceErr    error
	byNameErr        error
	byWebsiteErr     error
	websiteErr       error
	insertErr        error
	updateErr        error
	linkErr          error
	enrichErr        error
	statusErr        error
	deactivateErr    error
	inserted         []domain.Place
	insertedSources  []domain.PlaceSource
	updated          []domain.Place
	updatedSources   []domain.PlaceSource
	enriched         []domain.Place
	enrichedSources  []domain.PlaceSource
	enrichedPlaceIDs []int64
	linkedPlaceIDs   []int64
	statuses         map[int64]domain.PlaceStatus
	deactivatedSeen  []domain.SourceID
	cityID           int64
	deactivateCount  int
	websiteAvailable bool
	cityCalls        int
	pruneCalls       int
}

func (r *fakeRepository) CityID(_ context.Context, _ string) (int64, error) {
	r.cityCalls++
	return r.cityID, nil
}

func (r *fakeRepository) FindSource(_ context.Context, _, _ string, _ int64) (*StoredSource, error) {
	return r.findSourceResult, r.findSourceErr
}

func (r *fakeRepository) MatchPlaceByName(_ context.Context, _ int64, _ string, _ domain.Coordinates) (*PlaceMatch, error) {
	return r.byNameMatch, r.byNameErr
}

func (r *fakeRepository) MatchPlaceByWebsite(_ context.Context, _ string) (*PlaceMatch, error) {
	return r.byWebsiteMatch, r.byWebsiteErr
}

func (r *fakeRepository) WebsiteAvailable(_ context.Context, _ string, _ int64) (bool, error) {
	return r.websiteAvailable, r.websiteErr
}

func (r *fakeRepository) InsertPlace(_ context.Context, _ int64, source domain.PlaceSource, place domain.Place) error {
	if r.insertErr != nil {
		return r.insertErr
	}
	r.inserted = append(r.inserted, place)
	r.insertedSources = append(r.insertedSources, source)
	return nil
}

func (r *fakeRepository) UpdatePlace(_ context.Context, _ StoredSource, source domain.PlaceSource, place domain.Place) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	r.updated = append(r.updated, place)
	r.updatedSources = append(r.updatedSources, source)
	return nil
}

func (r *fakeRepository) LinkSource(_ context.Context, placeID int64, _ domain.PlaceSource) error {
	if r.linkErr != nil {
		return r.linkErr
	}
	r.linkedPlaceIDs = append(r.linkedPlaceIDs, placeID)
	return nil
}

func (r *fakeRepository) EnrichPlace(_ context.Context, placeID int64, source domain.PlaceSource, place domain.Place) error {
	if r.enrichErr != nil {
		return r.enrichErr
	}
	r.enrichedPlaceIDs = append(r.enrichedPlaceIDs, placeID)
	r.enriched = append(r.enriched, place)
	r.enrichedSources = append(r.enrichedSources, source)
	return nil
}

func (r *fakeRepository) SetPlaceStatus(_ context.Context, placeID int64, status domain.PlaceStatus) error {
	if r.statusErr != nil {
		return r.statusErr
	}
	if r.statuses == nil {
		r.statuses = make(map[int64]domain.PlaceStatus)
	}
	r.statuses[placeID] = status
	return nil
}

func (r *fakeRepository) DeactivateMissing(_ context.Context, _ int64, _ string, seen []domain.SourceID) (int, error) {
	r.pruneCalls++
	r.deactivatedSeen = seen
	if r.deactivateErr != nil {
		return 0, r.deactivateErr
	}
	return r.deactivateCount, nil
}

// fakeProvider serves a fixed candidate list.
type fakeProvider struct {
	fetchErr    error
	candidates  []domain.Candidate
	seen        []domain.SourceID
	diagnostics []domain.Diagnostic
	fetched     int
}

func (p *fakeProvider) Fetch(_ context.Context, _ domain.City) ([]domain.Candidate, error) {
	if p.fetchErr != nil {
		return nil, p.fetchErr
	}
	return p.candidates, nil
}

func (p *fakeProvider) Seen() []domain.SourceID { return p.seen }
func (p *fakeProvider) Fetched() int            { return p.fetched }
func (p *fakeProvider) Name() string            { return "fake" }
func (p *fakeProvider) Diagnostics() []domain.Diagnostic {
	return p.diagnostics
}

// testCandidate returns a storable candidate with every detail row filled.
func testCandidate() domain.Candidate {
	opens, closes := 600, 1140
	website := "https://museum.example"
	reason := "OSM opening_hours exception"
	currency := "RUB"
	amount := int64(30000)
	exceptionDate := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, time.May, 1, 10, 0, 0, 0, time.UTC)

	return domain.Candidate{
		Source: domain.PlaceSource{
			Provider:        "fake",
			ExternalType:    "node",
			ExternalID:      42,
			SourceURL:       "https://www.openstreetmap.org/node/42",
			SourceUpdatedAt: updatedAt,
		},
		Place: domain.Place{
			Name:                 "Музей",
			Description:          "Городской музей.",
			Address:              "Большая Покровская, 1",
			PlaceType:            domain.PlaceTypeInterior,
			Categories:           []domain.Category{domain.CategoryMuseum},
			Interests:            []domain.Interest{domain.InterestHistory},
			WebsiteURL:           &website,
			Latitude:             56.32,
			Longitude:            44.0,
			VisitDurationMinutes: 90,
			Status:               domain.PlaceStatusActive,
			OpeningHoursStatus:   domain.OpeningHoursStatusKnown,
			OpeningHours:         []domain.OpeningHours{{DayOfWeek: 1, OpensAt: &opens, ClosesAt: &closes}},
			Exceptions: []domain.OpeningHourException{{
				ExceptionDate: exceptionDate,
				IsClosed:      true,
				Reason:        reason,
			}},
			TicketPrices: []domain.TicketPrice{{
				VisitorCategory: domain.VisitorCategoryAdult,
				PriceStatus:     domain.PriceStatusPaid,
				PriceMinorUnits: &amount,
				Currency:        &currency,
				ValidFrom:       exceptionDate,
				VerifiedAt:      updatedAt,
			}},
		},
	}
}

// newImporter returns an importer with a fake repository and provider.
func newImporter() (*Importer, *fakeRepository, *fakeProvider) {
	repository := &fakeRepository{cityID: 7, websiteAvailable: true}
	provider := &fakeProvider{candidates: []domain.Candidate{testCandidate()}}
	return New(repository, provider, nil), repository, provider
}

func TestRun_InsertsNewPlace(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	candidate := testCandidate()

	stats, err := importer.Run(context.Background(), Options{City: "Nizhny Novgorod", BBox: "56.18,43.75,56.42,44.25"})

	require.NoError(t, err)
	assert.Equal(t, 1, stats.Mapped)
	assert.Equal(t, 1, stats.Inserted)
	require.Len(t, repository.inserted, 1)
	// Every detail row of the candidate reaches the repository.
	assert.Equal(t, candidate.Place, repository.inserted[0])
	assert.Equal(t, candidate.Source, repository.insertedSources[0])
	assert.Equal(t, int64(7), repository.cityID)
}

func TestRun_ReportsProviderDiagnostics(t *testing.T) {
	t.Parallel()

	importer, _, provider := newImporter()
	provider.diagnostics = []domain.Diagnostic{{Reason: "no matching category", Count: 3}}

	stats, err := importer.Run(context.Background(), Options{City: "Nizhny Novgorod", BBox: "1,1,2,2"})

	require.NoError(t, err)
	assert.Equal(t, provider.diagnostics, stats.Diagnostics)
}

func TestRun_RefreshesChangedSource(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.findSourceResult = &StoredSource{
		ID: 1, PlaceID: 5, Status: domain.PlaceStatusActive,
		UpdatedAt: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
	}

	stats, err := importer.Run(context.Background(), Options{City: "Nizhny Novgorod", BBox: "1,1,2,2", Refresh: true})

	require.NoError(t, err)
	assert.Equal(t, 1, stats.Updated)
	require.Len(t, repository.updated, 1)
	assert.Equal(t, testCandidate().Place, repository.updated[0])
	assert.Empty(t, repository.inserted)
}

// TestRun_RewritesUnchangedSource proves that an existing source is rewritten
// even when the upstream timestamp is unchanged: the stored copy may come
// from older mapping code, so it is never trusted to be current.
func TestRun_RewritesUnchangedSource(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.findSourceResult = &StoredSource{
		ID: 1, PlaceID: 5, Status: domain.PlaceStatusActive,
		UpdatedAt: testCandidate().Source.SourceUpdatedAt,
	}

	stats, err := importer.Run(context.Background(), Options{City: "Nizhny Novgorod", BBox: "1,1,2,2", Refresh: true})

	require.NoError(t, err)
	assert.Equal(t, 1, stats.Updated)
	assert.Zero(t, stats.Skipped)
	require.Len(t, repository.updated, 1)
	assert.Equal(t, testCandidate().Place, repository.updated[0])
	assert.Empty(t, repository.inserted)
}

func TestRun_SkipsUnchangedSourceWithoutRefresh(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.findSourceResult = &StoredSource{
		ID: 1, PlaceID: 5, Status: domain.PlaceStatusActive,
		UpdatedAt: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
	}

	stats, err := importer.Run(context.Background(), Options{City: "Nizhny Novgorod", BBox: "1,1,2,2", Refresh: false})

	require.NoError(t, err)
	assert.Equal(t, 1, stats.Skipped)
	assert.Empty(t, repository.updated)
}

func TestRun_ReactivatesInactiveSource(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.findSourceResult = &StoredSource{
		ID: 1, PlaceID: 5, Status: domain.PlaceStatusInactive,
		UpdatedAt: testCandidate().Source.SourceUpdatedAt,
	}

	stats, err := importer.Run(context.Background(), Options{City: "Nizhny Novgorod", BBox: "1,1,2,2", Refresh: false})

	require.NoError(t, err)
	assert.Equal(t, 1, stats.Updated)
	assert.Equal(t, domain.PlaceStatusActive, repository.statuses[5])
}

func TestRun_LinksToMatchedPlace(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.byNameMatch = &PlaceMatch{PlaceID: 9, Name: "Музей", Latitude: 56.32, Longitude: 44.0}

	stats, err := importer.Run(context.Background(), Options{City: "Nizhny Novgorod", BBox: "1,1,2,2"})

	require.NoError(t, err)
	assert.Equal(t, 1, stats.Updated)
	assert.Equal(t, []int64{9}, repository.linkedPlaceIDs)
	assert.Empty(t, repository.inserted)
}

func TestRun_InsertsChainBranchWithoutDuplicateWebsite(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.byWebsiteMatch = &PlaceMatch{PlaceID: 9, Name: "Другой музей", ByWebsite: true, Latitude: 56.32, Longitude: 44.0}

	stats, err := importer.Run(context.Background(), Options{City: "Nizhny Novgorod", BBox: "1,1,2,2"})

	require.NoError(t, err)
	assert.Equal(t, 1, stats.Inserted)
	require.Len(t, repository.inserted, 1)
	assert.Nil(t, repository.inserted[0].WebsiteURL)
}

func TestRun_DropsWebsiteOfARefreshedPlaceOwnedElsewhere(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.websiteAvailable = false
	repository.findSourceResult = &StoredSource{
		ID: 1, PlaceID: 5, Status: domain.PlaceStatusActive,
		UpdatedAt: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
	}

	_, err := importer.Run(context.Background(), Options{City: "Nizhny Novgorod", BBox: "1,1,2,2", Refresh: true})

	require.NoError(t, err)
	require.Len(t, repository.updated, 1)
	assert.Nil(t, repository.updated[0].WebsiteURL)
}

func TestRun_DropsAWebsiteAlreadyUsedByAnEarlierCandidate(t *testing.T) {
	t.Parallel()

	importer, repository, provider := newImporter()
	second := testCandidate()
	second.Source.ExternalID = 43
	provider.candidates = []domain.Candidate{testCandidate(), second}

	stats, err := importer.Run(context.Background(), Options{City: "Nizhny Novgorod", BBox: "1,1,2,2"})

	require.NoError(t, err)
	assert.Equal(t, 2, stats.Inserted)
	require.Len(t, repository.inserted, 2)
	assert.NotNil(t, repository.inserted[0].WebsiteURL)
	assert.Nil(t, repository.inserted[1].WebsiteURL)
}

func TestRun_CountsFailuresAndContinues(t *testing.T) {
	t.Parallel()

	importer, repository, provider := newImporter()
	repository.insertErr = errors.New("insert boom")
	provider.candidates = []domain.Candidate{testCandidate(), testCandidate()}

	stats, err := importer.Run(context.Background(), Options{City: "Nizhny Novgorod", BBox: "1,1,2,2"})

	require.NoError(t, err)
	assert.Equal(t, 2, stats.Failed)
	assert.Len(t, stats.FailureSamples, 2)
	assert.Contains(t, stats.FailureSamples[0], "insert boom")
}

func TestRun_DryRunDoesNotTouchRepository(t *testing.T) {
	t.Parallel()

	importer, repository, provider := newImporter()
	provider.fetched = 3

	stats, err := importer.Run(context.Background(), Options{
		City: "Nizhny Novgorod", BBox: "1,1,2,2", DryRun: true,
	})

	require.NoError(t, err)
	assert.Equal(t, 3, stats.Fetched)
	assert.Equal(t, 1, stats.Mapped)
	assert.Equal(t, 1, stats.Inserted)
	assert.Zero(t, repository.cityCalls)
	assert.Empty(t, repository.inserted)
}

func TestRun_PrunesOnlyOnCompleteUnlimitedRuns(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		seen       []domain.SourceID
		limit      int
		wantPruned bool
	}{
		{
			name:       "complete run prunes",
			seen:       []domain.SourceID{{Type: "node", ID: 42}},
			wantPruned: true,
		},
		{name: "limited run does not prune", seen: []domain.SourceID{{Type: "node", ID: 42}}, limit: 1},
		{name: "empty fetch does not prune"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			importer, repository, provider := newImporter()
			provider.seen = tt.seen
			repository.deactivateCount = 2

			stats, err := importer.Run(context.Background(), Options{
				City: "Nizhny Novgorod", BBox: "1,1,2,2", Limit: tt.limit,
			})

			require.NoError(t, err)
			if !tt.wantPruned {
				assert.Zero(t, repository.pruneCalls)
				assert.Zero(t, stats.Deactivated)
				return
			}
			assert.Equal(t, 1, repository.pruneCalls)
			assert.Equal(t, tt.seen, repository.deactivatedSeen)
			assert.Equal(t, 2, stats.Deactivated)
		})
	}
}

func TestRun_FetchErrorAborts(t *testing.T) {
	t.Parallel()

	importer, repository, provider := newImporter()
	provider.fetchErr = errors.New("overpass down")

	stats, err := importer.Run(context.Background(), Options{City: "Nizhny Novgorod", BBox: "1,1,2,2"})

	require.Error(t, err)
	require.ErrorContains(t, err, "overpass down")
	assert.Zero(t, stats.Mapped)
	assert.Empty(t, repository.inserted)
}

func TestRun_PruneErrorAborts(t *testing.T) {
	t.Parallel()

	importer, repository, provider := newImporter()
	provider.seen = []domain.SourceID{{Type: "node", ID: 42}}
	repository.deactivateErr = errors.New("prune boom")

	_, err := importer.Run(context.Background(), Options{City: "Nizhny Novgorod", BBox: "1,1,2,2"})

	require.ErrorContains(t, err, "prune boom")
}

func TestRun_EnrichesAMatchedPlaceInsteadOfLinking(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.byNameMatch = &PlaceMatch{Name: "Музей", PlaceID: 11, Latitude: 56.32, Longitude: 44.0}
	candidate := testCandidate()

	stats, err := importer.Run(context.Background(), Options{
		City: "Nizhny Novgorod", BBox: "56.18,43.75,56.42,44.25", Enrich: true, SkipPrune: true,
	})

	require.NoError(t, err)
	assert.Equal(t, 1, stats.Updated)
	assert.Empty(t, repository.linkedPlaceIDs)
	require.Len(t, repository.enriched, 1)
	assert.Equal(t, int64(11), repository.enrichedPlaceIDs[0])
	assert.Equal(t, candidate.Place, repository.enriched[0])
	assert.Equal(t, candidate.Source, repository.enrichedSources[0])
}

func TestRun_EnrichesAnActiveStoredSource(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.findSourceResult = &StoredSource{ID: 5, PlaceID: 9, Status: domain.PlaceStatusActive}

	stats, err := importer.Run(context.Background(), Options{
		City: "Nizhny Novgorod", BBox: "56.18,43.75,56.42,44.25",
		Enrich: true, SkipPrune: true, Refresh: true,
	})

	require.NoError(t, err)
	assert.Equal(t, 1, stats.Updated)
	assert.Equal(t, []int64{9}, repository.enrichedPlaceIDs)
}

func TestRun_SkipsEnrichmentWithoutRefresh(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.findSourceResult = &StoredSource{ID: 5, PlaceID: 9, Status: domain.PlaceStatusActive}

	stats, err := importer.Run(context.Background(), Options{
		City: "Nizhny Novgorod", BBox: "56.18,43.75,56.42,44.25", Enrich: true, SkipPrune: true,
	})

	require.NoError(t, err)
	assert.Equal(t, 1, stats.Skipped)
	assert.Empty(t, repository.enrichedPlaceIDs)
}

func TestRun_DoesNotEnrichAnInactivePlace(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.findSourceResult = &StoredSource{ID: 5, PlaceID: 9, Status: domain.PlaceStatusInactive}

	stats, err := importer.Run(context.Background(), Options{
		City: "Nizhny Novgorod", BBox: "56.18,43.75,56.42,44.25",
		Enrich: true, SkipPrune: true, Refresh: true,
	})

	require.NoError(t, err)
	assert.Equal(t, 1, stats.Skipped)
	assert.Empty(t, repository.enrichedPlaceIDs)
	assert.Empty(t, repository.statuses)
}

func TestRun_CountsEnrichFailure(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newImporter()
	repository.findSourceResult = &StoredSource{ID: 5, PlaceID: 9, Status: domain.PlaceStatusActive}
	repository.enrichErr = errors.New("enrich failed")

	stats, err := importer.Run(context.Background(), Options{
		City: "Nizhny Novgorod", BBox: "56.18,43.75,56.42,44.25",
		Enrich: true, SkipPrune: true, Refresh: true,
	})

	require.NoError(t, err)
	assert.Equal(t, 1, stats.Failed)
	assert.Equal(t, []string{"enrich failed"}, stats.FailureSamples)
}

func TestRun_SkipPruneKeepsMissingPlaces(t *testing.T) {
	t.Parallel()

	importer, repository, provider := newImporter()
	provider.seen = []domain.SourceID{{Type: "node", ID: 1}}

	stats, err := importer.Run(context.Background(), Options{
		City: "Nizhny Novgorod", BBox: "56.18,43.75,56.42,44.25", SkipPrune: true,
	})

	require.NoError(t, err)
	assert.Zero(t, stats.Deactivated)
	assert.Zero(t, repository.pruneCalls)
}

func TestStatsRecord_KeepsASampleOfFailures(t *testing.T) {
	t.Parallel()

	var stats Stats
	for index := range 10 {
		stats.record(outcomeFailed, fmt.Errorf("store %d", index))
	}

	assert.Equal(t, 10, stats.Failed)
	assert.Len(t, stats.FailureSamples, maxFailureSamples)
	assert.Equal(t, "store 0", stats.FailureSamples[0])
}

func TestSyncCandidates_ReportsProgress(t *testing.T) {
	t.Parallel()

	var snapshots []Stats
	options := Options{
		DryRun:     true,
		OnProgress: func(stats Stats) { snapshots = append(snapshots, stats) },
	}
	var stats Stats

	err := (&Importer{}).syncCandidates(context.Background(), 0, make([]domain.Candidate, progressInterval+1), options, &stats)

	require.NoError(t, err)
	assert.Equal(t, progressInterval+1, stats.Mapped)
	require.Len(t, snapshots, 1)
	assert.Equal(t, progressInterval, snapshots[0].Mapped)
}

func TestSyncCandidates_StopsOnCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var stats Stats
	err := (&Importer{}).syncCandidates(ctx, 0, []domain.Candidate{{}}, Options{}, &stats)

	require.ErrorIs(t, err, context.Canceled)
	assert.Zero(t, stats.Mapped)
}
