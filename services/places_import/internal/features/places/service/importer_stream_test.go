package places_service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// testBBox is a valid bounding box for runs without a geocoder.
const testBBox = "56.0,43.0,57.0,45.0"

// streamingFakeProvider is a fakeProvider that also streams its candidates.
type streamingFakeProvider struct {
	*fakeProvider
	streamErr error
}

func (p *streamingFakeProvider) Stream(ctx context.Context, _ domain.City, yield func(domain.Candidate) error) error {
	if p.streamErr != nil {
		return p.streamErr
	}
	for _, candidate := range p.candidates {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := yield(candidate); err != nil {
			return err
		}
	}
	return nil
}

// batchFakeRepository wraps fakeRepository with a transactional InBatch: it
// can fail a whole batch or its first insert, and restores the recorded state
// when the batch rolls back.
type batchFakeRepository struct {
	*fakeRepository
	batchErr   error
	batchSizes []int
	batches    int
	// failFirstInsert makes the first insert of a batch fail.
	failFirstInsert bool
}

func (r *batchFakeRepository) InBatch(_ context.Context, fn func(PlaceRepository) error) error {
	r.batches++
	if r.batchErr != nil {
		return r.batchErr
	}
	snapshot := repoSnapshot{
		inserted:        append([]domain.Place(nil), r.inserted...),
		insertedSources: append([]domain.PlaceSource(nil), r.insertedSources...),
	}
	before := len(r.inserted)
	if err := fn(r.fakeRepository); err != nil {
		r.inserted, r.insertedSources = snapshot.inserted, snapshot.insertedSources
		return err
	}
	r.batchSizes = append(r.batchSizes, len(r.inserted)-before)
	return nil
}

func (r *batchFakeRepository) InsertPlace(ctx context.Context, cityID int64, source domain.PlaceSource, place domain.Place) error {
	if r.failFirstInsert {
		r.failFirstInsert = false
		return errors.New("insert boom")
	}
	return r.fakeRepository.InsertPlace(ctx, cityID, source, place)
}

// repoSnapshot is the recorded state one batch can roll back.
type repoSnapshot struct {
	inserted        []domain.Place
	insertedSources []domain.PlaceSource
}

// streamCandidates returns count distinct storable candidates.
func streamCandidates(count int) []domain.Candidate {
	candidates := make([]domain.Candidate, 0, count)
	for index := range count {
		candidate := testCandidate()
		candidate.Source.ExternalID = int64(index + 1)
		candidate.Place.Name = fmt.Sprintf("Место %d", index+1)
		candidate.Place.WebsiteURL = nil
		candidates = append(candidates, candidate)
	}
	return candidates
}

// newStreamImporter returns an importer over a streaming provider.
func newStreamImporter(count int) (*Importer, *fakeRepository, *streamingFakeProvider) {
	repository := &fakeRepository{cityID: 7, websiteAvailable: true}
	provider := &streamingFakeProvider{fakeProvider: &fakeProvider{candidates: streamCandidates(count)}}
	return New(repository, provider, nil), repository, provider
}

func TestRun_StreamsAllCandidates(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newStreamImporter(3)
	stats, err := importer.Run(context.Background(), Options{City: "Нижний Новгород", BBox: testBBox})
	require.NoError(t, err)
	require.Equal(t, 3, stats.Mapped)
	require.Equal(t, 3, stats.Inserted)
	require.Len(t, repository.inserted, 3)
}

func TestRun_StreamRespectsLimit(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newStreamImporter(5)
	stats, err := importer.Run(context.Background(), Options{City: "Нижний Новгород", BBox: testBBox, Limit: 2})
	require.NoError(t, err)
	require.Equal(t, 2, stats.Mapped)
	require.Equal(t, 2, stats.Inserted)
	require.Len(t, repository.inserted, 2)
}

func TestRun_StreamStoresCandidatesInBatches(t *testing.T) {
	t.Parallel()

	repository := &batchFakeRepository{fakeRepository: &fakeRepository{cityID: 7, websiteAvailable: true}}
	provider := &streamingFakeProvider{fakeProvider: &fakeProvider{candidates: streamCandidates(5)}}
	stats, err := New(repository, provider, nil).Run(context.Background(), Options{
		City: "Нижний Новгород", BBox: testBBox, BatchSize: 2,
	})
	require.NoError(t, err)
	require.Equal(t, 5, stats.Inserted)
	require.Equal(t, []int{2, 2, 1}, repository.batchSizes)
}

func TestRun_StreamFallsBackWhenTheBatchTransactionFails(t *testing.T) {
	t.Parallel()

	repository := &batchFakeRepository{
		fakeRepository: &fakeRepository{cityID: 7, websiteAvailable: true},
		batchErr:       errors.New("begin failed"),
	}
	provider := &streamingFakeProvider{fakeProvider: &fakeProvider{candidates: streamCandidates(3)}}
	stats, err := New(repository, provider, nil).Run(context.Background(), Options{
		City: "Нижний Новгород", BBox: testBBox, BatchSize: 2,
	})
	require.NoError(t, err)
	require.Equal(t, 3, stats.Inserted)
	require.Zero(t, stats.Failed)
	// The first batch fails and falls back to per-candidate storage; the
	// second batch commits normally.
	require.Equal(t, 2, repository.batches)
	require.Len(t, repository.inserted, 3)
}

func TestRun_StreamRetriesBatchCandidatesAfterOneFails(t *testing.T) {
	t.Parallel()

	repository := &batchFakeRepository{
		fakeRepository:  &fakeRepository{cityID: 7, websiteAvailable: true},
		failFirstInsert: true,
	}
	provider := &streamingFakeProvider{fakeProvider: &fakeProvider{candidates: streamCandidates(2)}}
	stats, err := New(repository, provider, nil).Run(context.Background(), Options{
		City: "Нижний Новгород", BBox: testBBox, BatchSize: 2,
	})
	require.NoError(t, err)
	require.Equal(t, 2, stats.Inserted)
	require.Zero(t, stats.Failed)
	require.Equal(t, 1, repository.batches)
	require.Len(t, repository.inserted, 2)
}

func TestRun_StreamDryRunDoesNotTouchTheRepository(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newStreamImporter(3)
	stats, err := importer.Run(context.Background(), Options{City: "Нижний Новгород", BBox: testBBox, DryRun: true})
	require.NoError(t, err)
	require.Equal(t, 3, stats.Inserted)
	require.Empty(t, repository.inserted)
	require.Zero(t, repository.cityCalls)
}

func TestRun_StreamErrorAborts(t *testing.T) {
	t.Parallel()

	importer, _, provider := newStreamImporter(1)
	provider.streamErr = errors.New("stream failed")
	_, err := importer.Run(context.Background(), Options{City: "Нижний Новгород", BBox: testBBox})
	require.ErrorContains(t, err, "stream failed")
}

func TestRun_StreamStopsOnCancellation(t *testing.T) {
	t.Parallel()

	importer, repository, _ := newStreamImporter(3)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	stats, err := importer.Run(ctx, Options{City: "Нижний Новгород", BBox: testBBox})
	require.ErrorIs(t, err, context.Canceled)
	require.Zero(t, stats.Mapped)
	require.Empty(t, repository.inserted)
}
