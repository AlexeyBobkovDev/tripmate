package places_service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

const (
	// progressInterval is the number of processed candidates between two
	// Options.OnProgress calls.
	progressInterval = 100
	// maxFailureSamples caps how many storage errors Stats keeps.
	maxFailureSamples = 5
	// defaultBatchSize is how many streamed candidates are stored in one
	// transaction when Options.BatchSize is zero.
	defaultBatchSize = 100
	// mergeRadiusMeters is the distance at which the same name is strong
	// evidence that two records describe one place.
	mergeRadiusMeters = 50.0
	// maxAmbiguousSamples caps the listed probable duplicates of one run.
	maxAmbiguousSamples = 10
)

// errLimitReached stops a stream once the mapped limit is reached.
var errLimitReached = errors.New("limit reached")

// errBatchRollback forces a batch transaction to roll back when one candidate
// failed, so the whole batch can be retried individually.
var errBatchRollback = errors.New("batch rolled back")

// Options controls one sync run.
type Options struct {
	// OnProgress, when set, receives a snapshot of the statistics after every
	// progressInterval processed candidates.
	OnProgress func(Stats)
	// City is the free-form city name; it is stored under its canonical
	// English name.
	City string
	// BBox is an Overpass bounding box in south,west,north,east order. When
	// empty, a documented default or the geocoder resolves the city.
	BBox string
	// Limit caps how many mapped candidates are processed. Zero means all.
	Limit int
	// DryRun maps and reports without touching the database.
	DryRun bool
	// Refresh rewrites every existing place from upstream data, even when
	// the timestamp is unchanged, so stored copies always match what the
	// current mapper produces. When false, existing sources are only
	// skipped (an inactive place is still reactivated).
	Refresh bool
	// Enrich merges candidates into matched places instead of rewriting
	// them: only the fields the provider owns are updated. Use it for
	// providers that contribute details, such as opening hours, to places
	// imported from another source.
	Enrich bool
	// SkipPrune keeps places whose upstream records disappeared. Use it when
	// a fetch may be partial, for example because of pagination caps, so an
	// unseen record is no proof that it is gone.
	SkipPrune bool
	// BatchSize is how many streamed candidates are stored in one database
	// transaction. Zero uses defaultBatchSize. A batch that fails is retried
	// candidate by candidate, so one bad record does not lose the others.
	BatchSize int
}

// batchSize returns the configured batch size or the default.
func (o Options) batchSize() int {
	if o.BatchSize > 0 {
		return o.BatchSize
	}
	return defaultBatchSize
}

// Stats summarizes one sync run. In dry-run mode Inserted counts candidates
// that would be written because no database classification is performed.
type Stats struct {
	// FailureSamples holds the first storage errors of the run, capped at
	// maxFailureSamples entries, so failures are diagnosable from the report.
	FailureSamples []string
	// Diagnostics explains records the provider dropped or could not map,
	// most frequent first.
	Diagnostics []domain.Diagnostic
	// Fetched is the number of upstream records read by the provider.
	Fetched int
	// Mapped is the number of candidates processed.
	Mapped int
	// Inserted is the number of new places written.
	Inserted int
	// Updated is the number of refreshed places or linked sources.
	Updated int
	// Skipped is the number of candidates whose source was up to date.
	Skipped int
	// Failed is the number of candidates that could not be stored.
	Failed int
	// Deactivated is the number of places marked inactive because their
	// upstream records disappeared.
	Deactivated int
}

// Importer synchronizes places from one provider into one repository.
type Importer struct {
	// Repository stores the fetched places.
	Repository PlaceRepository
	// Provider fetches upstream places.
	Provider Provider
	// Geocoder resolves the city name and bounding box. It may be nil, in
	// which case only an explicit bbox works.
	Geocoder Geocoder
	// ambiguous holds the probable duplicates of the last Run that were not
	// merged, and ambiguousTotal counts all of them.
	ambiguous      []AmbiguousMatch
	ambiguousTotal int
}

// New returns an Importer for the given parts.
func New(repository PlaceRepository, provider Provider, geocoder Geocoder) *Importer {
	return &Importer{Repository: repository, Provider: provider, Geocoder: geocoder}
}

// Run synchronizes places for one city and returns the run statistics. A
// fetch, city or cancellation error aborts the run; an error while storing one
// element is counted in Stats.Failed and the run continues. On error the
// returned statistics contain everything collected so far.
func (i *Importer) Run(ctx context.Context, options Options) (Stats, error) {
	var stats Stats
	i.ambiguous = nil
	i.ambiguousTotal = 0

	city, err := ResolveCity(ctx, options.City, options.BBox, i.Geocoder)
	if err != nil {
		return stats, err
	}

	cityID := int64(0)
	prepareCity := func() error {
		if options.DryRun {
			return nil
		}
		id, err := i.Repository.CityID(ctx, city.Name)
		if err != nil {
			return err
		}
		cityID = id
		return nil
	}

	var syncErr error
	if streamer, ok := i.Provider.(StreamingProvider); ok {
		if err := prepareCity(); err != nil {
			return stats, err
		}
		syncErr = i.syncStream(ctx, cityID, streamer, city, options, &stats)
	} else {
		candidates, fetchErr := i.Provider.Fetch(ctx, city)
		if fetchErr != nil {
			return stats, fmt.Errorf("fetch %s places: %w", i.Provider.Name(), fetchErr)
		}
		if err := prepareCity(); err != nil {
			return stats, err
		}
		syncErr = i.syncCandidates(ctx, cityID, candidates, options, &stats)
	}
	stats.Fetched = i.Provider.Fetched()
	if diagnosing, ok := i.Provider.(DiagnosticsProvider); ok {
		stats.Diagnostics = diagnosing.Diagnostics()
	}
	if syncErr != nil {
		return stats, syncErr
	}

	// Keep the database actual: after a complete, unlimited fetch, deactivate
	// places whose upstream records disappeared. A failed fetch aborts Run
	// before this point, a limited run must not deactivate the rest, and a
	// provider whose fetch may be partial skips the prune.
	if !options.DryRun && !options.SkipPrune && options.Limit == 0 && len(i.Provider.Seen()) > 0 {
		deactivated, pruneErr := i.Repository.DeactivateMissing(ctx, cityID, i.Provider.Name(), i.Provider.Seen())
		if pruneErr != nil {
			return stats, pruneErr
		}
		stats.Deactivated = deactivated
	}
	return stats, nil
}

// syncCandidates persists candidates until the limit is reached and records
// every outcome in stats. Dry runs only count the candidates. It stops when the
// context is canceled and reports progress through Options.OnProgress.
func (i *Importer) syncCandidates(
	ctx context.Context,
	cityID int64,
	candidates []domain.Candidate,
	options Options,
	stats *Stats,
) error {
	usedWebsites := make(map[string]struct{})
	for _, candidate := range candidates {
		if err := ctx.Err(); err != nil {
			return err
		}
		if options.Limit > 0 && stats.Mapped >= options.Limit {
			break
		}
		stats.Mapped++

		if options.DryRun {
			stats.Inserted++
		} else {
			result, storeErr := i.persistCandidate(ctx, cityID, candidate, options, usedWebsites)
			stats.record(result, storeErr)
		}

		if options.OnProgress != nil && stats.Mapped%progressInterval == 0 {
			options.OnProgress(*stats)
		}
	}
	return nil
}

// syncStream persists streamed candidates with a bounded buffer. It stops when
// the context is canceled or the limit is reached, and reports progress after
// every flushed batch.
func (i *Importer) syncStream(
	ctx context.Context,
	cityID int64,
	streamer StreamingProvider,
	city domain.City,
	options Options,
	stats *Stats,
) error {
	usedWebsites := make(map[string]struct{})
	batch := make([]domain.Candidate, 0, options.batchSize())
	flush := func() {
		if len(batch) == 0 {
			return
		}
		i.persistBatch(ctx, cityID, batch, options, usedWebsites, stats)
		batch = batch[:0]
		if options.OnProgress != nil {
			options.OnProgress(*stats)
		}
	}

	err := streamer.Stream(ctx, city, func(candidate domain.Candidate) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if options.Limit > 0 && stats.Mapped >= options.Limit {
			return errLimitReached
		}
		stats.Mapped++
		if options.DryRun {
			stats.Inserted++
			return nil
		}
		batch = append(batch, candidate)
		if len(batch) < options.batchSize() {
			return nil
		}
		flush()
		return nil
	})
	if errors.Is(err, errLimitReached) {
		err = nil
	}
	if err != nil {
		return err
	}
	flush()
	return nil
}

// persistBatch stores one buffer of candidates. When the repository supports
// transactions, the whole batch is one transaction; a batch that fails is
// retried candidate by candidate so one bad record does not lose the rest.
func (i *Importer) persistBatch(
	ctx context.Context,
	cityID int64,
	batch []domain.Candidate,
	options Options,
	usedWebsites map[string]struct{},
	stats *Stats,
) {
	batched, ok := i.Repository.(BatchRepository)
	if !ok {
		i.persistEach(ctx, cityID, batch, options, usedWebsites, stats)
		return
	}

	trial := *stats
	used := cloneSet(usedWebsites)
	err := batched.InBatch(ctx, func(repo PlaceRepository) error {
		original := i.Repository
		i.Repository = repo
		defer func() { i.Repository = original }()
		for _, candidate := range batch {
			if err := ctx.Err(); err != nil {
				return err
			}
			result, storeErr := i.persistCandidate(ctx, cityID, candidate, options, used)
			trial.record(result, storeErr)
		}
		if trial.Failed > stats.Failed {
			return errBatchRollback
		}
		return nil
	})
	if err == nil {
		*stats = trial
		for website := range used {
			usedWebsites[website] = struct{}{}
		}
		return
	}
	// The batch transaction rolled back: retry every candidate on its own.
	i.persistEach(ctx, cityID, batch, options, usedWebsites, stats)
}

// persistEach stores candidates one by one, recording every outcome.
func (i *Importer) persistEach(
	ctx context.Context,
	cityID int64,
	batch []domain.Candidate,
	options Options,
	usedWebsites map[string]struct{},
	stats *Stats,
) {
	for _, candidate := range batch {
		if err := ctx.Err(); err != nil {
			return
		}
		result, storeErr := i.persistCandidate(ctx, cityID, candidate, options, usedWebsites)
		stats.record(result, storeErr)
	}
}

// cloneSet copies a string set, so a rolled back batch leaves no traces.
func cloneSet(set map[string]struct{}) map[string]struct{} {
	cloned := make(map[string]struct{}, len(set))
	for key := range set {
		cloned[key] = struct{}{}
	}
	return cloned
}

// outcome is the result of storing one candidate.
type outcome int

const (
	// outcomeInserted means a new place and its source were written.
	outcomeInserted outcome = iota
	// outcomeUpdated means a place was refreshed or a source was linked.
	outcomeUpdated
	// outcomeSkipped means the stored source was already current.
	outcomeSkipped
	// outcomeFailed means the candidate could not be stored.
	outcomeFailed
)

// record adds one outcome to the statistics. A failed candidate keeps its
// error message until maxFailureSamples entries are collected.
func (s *Stats) record(result outcome, err error) {
	switch result {
	case outcomeInserted:
		s.Inserted++
	case outcomeUpdated:
		s.Updated++
	case outcomeSkipped:
		s.Skipped++
	case outcomeFailed:
		s.Failed++
		if err != nil && len(s.FailureSamples) < maxFailureSamples {
			s.FailureSamples = append(s.FailureSamples, err.Error())
		}
	}
}

// persistCandidate stores one candidate and reports the outcome. It refreshes
// or enriches an existing source, links the source to a matching place, or
// inserts a new place.
func (i *Importer) persistCandidate(
	ctx context.Context,
	cityID int64,
	candidate domain.Candidate,
	options Options,
	usedWebsites map[string]struct{},
) (outcome, error) {
	source, err := i.Repository.FindSource(
		ctx, candidate.Source.Provider, candidate.Source.ExternalType, candidate.Source.ExternalID,
	)
	if err != nil {
		return outcomeFailed, err
	}
	if source != nil {
		if options.Enrich {
			return i.enrichCandidate(ctx, source, candidate, options.Refresh)
		}
		return i.refreshCandidate(ctx, source, candidate, options.Refresh)
	}
	return i.linkOrInsert(ctx, cityID, candidate, usedWebsites, options.Enrich)
}

// refreshCandidate rewrites a stored source from the latest upstream data.
// With refresh every detail row is replaced, even when the upstream timestamp
// is unchanged, because the stored copy may come from older mapping code or
// have been changed by hand; the rewrite also reactivates an inactive place.
// Without refresh an existing source is skipped, except that an inactive
// place is reactivated since it clearly exists upstream.
func (i *Importer) refreshCandidate(
	ctx context.Context,
	source *StoredSource,
	candidate domain.Candidate,
	refresh bool,
) (outcome, error) {
	if !refresh {
		if source.Status == domain.PlaceStatusActive {
			return outcomeSkipped, nil
		}
		if err := i.Repository.SetPlaceStatus(ctx, source.PlaceID, domain.PlaceStatusActive); err != nil {
			return outcomeFailed, err
		}
		return outcomeUpdated, nil
	}

	free, websiteErr := i.websiteIsFreeForPlace(ctx, candidate.Place.WebsiteURL, source.PlaceID)
	if websiteErr != nil {
		return outcomeFailed, websiteErr
	}
	if !free {
		candidate.Place.WebsiteURL = nil
	}
	if err := i.Repository.UpdatePlace(ctx, *source, candidate.Source, candidate.Place); err != nil {
		return outcomeFailed, err
	}
	return outcomeUpdated, nil
}

// enrichCandidate merges a stored source into its place without rewriting the
// fields the provider does not own. Only active places are enriched: an
// enrichment provider does not prove that an inactive place still exists, so
// it never reactivates one.
func (i *Importer) enrichCandidate(
	ctx context.Context,
	source *StoredSource,
	candidate domain.Candidate,
	refresh bool,
) (outcome, error) {
	if !refresh || source.Status != domain.PlaceStatusActive {
		return outcomeSkipped, nil
	}
	return i.enrichMatched(ctx, source.PlaceID, candidate)
}

// linkOrInsert attaches a candidate to an existing place or inserts a new one.
// Only strong evidence merges: the same name within mergeRadiusMeters, or a
// shared website with the same name or within tightMergeRadiusMeters. Anything
// else is recorded as ambiguous and inserted separately, so a chain branch is
// never destructively merged. When enriching, a match receives the
// provider-owned details instead of just a source link.
func (i *Importer) linkOrInsert(
	ctx context.Context,
	cityID int64,
	candidate domain.Candidate,
	usedWebsites map[string]struct{},
	enrich bool,
) (outcome, error) {
	match, ambiguous, err := i.resolveMatch(ctx, cityID, &candidate)
	if err != nil {
		return outcomeFailed, err
	}
	if ambiguous != nil {
		i.recordAmbiguous(*ambiguous)
		return i.insertCandidate(ctx, cityID, candidate, usedWebsites)
	}
	if match != nil {
		if enrich {
			return i.enrichMatched(ctx, match.PlaceID, candidate)
		}
		if linkErr := i.Repository.LinkSource(ctx, match.PlaceID, candidate.Source); linkErr != nil {
			return outcomeFailed, linkErr
		}
		return outcomeUpdated, nil
	}
	return i.insertCandidate(ctx, cityID, candidate, usedWebsites)
}

// enrichMatched merges a candidate into a place that has no source row yet,
// clearing a website already owned by another place.
func (i *Importer) enrichMatched(ctx context.Context, placeID int64, candidate domain.Candidate) (outcome, error) {
	free, err := i.websiteIsFreeForPlace(ctx, candidate.Place.WebsiteURL, placeID)
	if err != nil {
		return outcomeFailed, err
	}
	if !free {
		candidate.Place.WebsiteURL = nil
	}
	if err := i.Repository.EnrichPlace(ctx, placeID, candidate.Source, candidate.Place); err != nil {
		return outcomeFailed, err
	}
	return outcomeUpdated, nil
}

// AmbiguousMatch is a probable duplicate that a run refused to merge because
// the evidence was not strong enough.
type AmbiguousMatch struct {
	// Reason explains the conflicting signals.
	Reason string
	// CandidateName and ExistingName are the names of the two records.
	CandidateName, ExistingName string
	// ExistingPlaceID is the stored place the candidate resembled.
	ExistingPlaceID int64
	// DistanceMeters is the distance between their coordinates.
	DistanceMeters float64
}

// Ambiguities returns the probable duplicates of the last Run that were not
// merged, capped at maxAmbiguousSamples.
func (i *Importer) Ambiguities() []AmbiguousMatch { return i.ambiguous }

// AmbiguityCount returns how many probable duplicates the last Run refused to
// merge.
func (i *Importer) AmbiguityCount() int { return i.ambiguousTotal }

// recordAmbiguous keeps a bounded sample of the refused merges.
func (i *Importer) recordAmbiguous(match AmbiguousMatch) {
	i.ambiguousTotal++
	if len(i.ambiguous) < maxAmbiguousSamples {
		i.ambiguous = append(i.ambiguous, match)
	}
}

// resolveMatch finds a stored place for a candidate without a source row. It
// returns a match only on strong evidence; otherwise a non-nil AmbiguousMatch
// explains why the candidate must be stored separately. A website owned by a
// place that is not the merge target is cleared from the candidate, because
// places.website_url is unique.
func (i *Importer) resolveMatch(
	ctx context.Context,
	cityID int64,
	candidate *domain.Candidate,
) (*PlaceMatch, *AmbiguousMatch, error) {
	byName, err := i.Repository.MatchPlaceByName(ctx, cityID, candidate.Place.Name, candidate.Place.Coordinates())
	if err != nil {
		return nil, nil, err
	}
	var byWebsite *PlaceMatch
	if candidate.Place.WebsiteURL != nil {
		byWebsite, err = i.Repository.MatchPlaceByWebsite(ctx, *candidate.Place.WebsiteURL)
		if err != nil {
			return nil, nil, err
		}
	}
	if byName == nil && byWebsite == nil {
		return nil, nil, nil
	}

	// The website belongs to some place; keep it only when that place is the
	// one the candidate merges into.
	if byWebsite != nil && (byName == nil || byName.PlaceID != byWebsite.PlaceID) {
		candidate.Place.WebsiteURL = nil
	}

	if byName != nil && byWebsite != nil && byName.PlaceID != byWebsite.PlaceID {
		return nil, &AmbiguousMatch{
			Reason:          "name and website point to different places",
			CandidateName:   candidate.Place.Name,
			ExistingName:    byName.Name,
			ExistingPlaceID: byName.PlaceID,
			DistanceMeters:  distanceMeters(candidate.Place.Coordinates(), byName),
		}, nil
	}

	if byName != nil {
		distance := distanceMeters(candidate.Place.Coordinates(), byName)
		if distance > mergeRadiusMeters {
			return nil, &AmbiguousMatch{
				Reason:          fmt.Sprintf("same name but %.0f m apart", distance),
				CandidateName:   candidate.Place.Name,
				ExistingName:    byName.Name,
				ExistingPlaceID: byName.PlaceID,
				DistanceMeters:  distance,
			}, nil
		}
		return byName, nil, nil
	}

	distance := distanceMeters(candidate.Place.Coordinates(), byWebsite)
	if sameName(byWebsite.Name, candidate.Place.Name) {
		return byWebsite, nil, nil
	}
	return nil, &AmbiguousMatch{
		Reason:          fmt.Sprintf("same website but a different name and %.0f m apart", distance),
		CandidateName:   candidate.Place.Name,
		ExistingName:    byWebsite.Name,
		ExistingPlaceID: byWebsite.PlaceID,
		DistanceMeters:  distance,
	}, nil
}

// distanceMeters returns the great-circle distance between a candidate and a
// stored place.
func distanceMeters(from domain.Coordinates, to *PlaceMatch) float64 {
	const earthRadiusMeters = 6371000.0

	lat1 := from.Latitude * math.Pi / 180
	lat2 := to.Latitude * math.Pi / 180
	deltaLat := (to.Latitude - from.Latitude) * math.Pi / 180
	deltaLon := (to.Longitude - from.Longitude) * math.Pi / 180

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(deltaLon/2)*math.Sin(deltaLon/2)
	return 2 * earthRadiusMeters * math.Asin(math.Sqrt(a))
}

// insertCandidate writes a new place and source, clearing a website already
// used by another place or by an earlier candidate of this run.
func (i *Importer) insertCandidate(
	ctx context.Context,
	cityID int64,
	candidate domain.Candidate,
	usedWebsites map[string]struct{},
) (outcome, error) {
	free, err := i.websiteIsFree(ctx, candidate.Place.WebsiteURL, usedWebsites)
	if err != nil {
		return outcomeFailed, err
	}
	if !free {
		candidate.Place.WebsiteURL = nil
	}

	if err := i.Repository.InsertPlace(ctx, cityID, candidate.Source, candidate.Place); err != nil {
		return outcomeFailed, err
	}
	if candidate.Place.WebsiteURL != nil {
		usedWebsites[*candidate.Place.WebsiteURL] = struct{}{}
	}
	return outcomeInserted, nil
}

// websiteIsFree reports whether the website is unused by stored places and by
// earlier candidates of this run, since places.website_url is unique.
func (i *Importer) websiteIsFree(ctx context.Context, website *string, used map[string]struct{}) (bool, error) {
	if website == nil {
		return true, nil
	}
	if _, ok := used[*website]; ok {
		return false, nil
	}
	return i.Repository.WebsiteAvailable(ctx, *website, 0)
}

// websiteIsFreeForPlace reports whether the website is unused by every place
// except the one being refreshed.
func (i *Importer) websiteIsFreeForPlace(ctx context.Context, website *string, placeID int64) (bool, error) {
	if website == nil {
		return true, nil
	}
	return i.Repository.WebsiteAvailable(ctx, *website, placeID)
}

// sameName compares place names ignoring case and surrounding spaces.
func sameName(left, right string) bool {
	return strings.EqualFold(strings.TrimSpace(left), strings.TrimSpace(right))
}
