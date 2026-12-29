package places_osm_provider

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// ErrPBFNoOpener is returned when the provider has no file opener.
var ErrPBFNoOpener = errors.New("osm pbf provider has no file opener")

const (
	// defaultPBFEnrichBatch bounds how many nodes wait for one Wikipedia
	// request batch.
	defaultPBFEnrichBatch = 200
	// dropReasonOutsideBBox explains nodes excluded by the optional filter.
	dropReasonOutsideBBox = "outside bbox"
	// dropReasonSkippedWays and dropReasonSkippedRelations explain the
	// non-node elements of a PBF file: they have no single coordinate.
	dropReasonSkippedWays      = "ways are not imported"
	dropReasonSkippedRelations = "relations are not imported"
)

// PBFProvider streams OpenStreetMap places from a local OSM PBF file, such as
// a Geofabrik extract. It applies exactly the same tag filtering and mapping as
// the Overpass provider, but reads the file block by block instead of holding a
// whole region in memory.
type PBFProvider struct {
	// Open returns the PBF file. It is called once per run.
	Open func() (io.ReadCloser, error)
	// Filter, when set, drops nodes outside the box. It keeps an extract of a
	// whole region usable for one city.
	Filter *domain.BBox
	// Wikipedia fills missing descriptions and websites from the wikipedia
	// and wikidata tags in batches. A nil value disables the enrichment.
	Wikipedia *WikiEnricher
	// Mapper selects the output language and default ticket currency. The
	// zero value keeps Russian names and RUB.
	Mapper Mapper
	// Now supplies the clock for elements without an upstream timestamp.
	// A nil value uses time.Now.
	Now func() time.Time
	// diagnostics explains the elements the last Stream dropped.
	diagnostics []domain.Diagnostic
	// EnrichBatch is the number of nodes per Wikipedia batch. Zero uses
	// defaultPBFEnrichBatch.
	EnrichBatch int
	// fetched is the raw node count of the last Stream call.
	fetched int
}

// Name returns the stable provider name stored in place_sources.
func (p *PBFProvider) Name() string { return ProviderName }

// Fetched returns the raw node count of the last Stream call.
func (p *PBFProvider) Fetched() int { return p.fetched }

// Seen always returns nil: retaining the identities of millions of nodes would
// defeat bounded memory. A bulk import therefore never deactivates missing
// places; run a prune separately with a complete Overpass fetch.
func (p *PBFProvider) Seen() []domain.SourceID { return nil }

// Diagnostics explains the elements the last Stream dropped, most frequent
// first.
func (p *PBFProvider) Diagnostics() []domain.Diagnostic { return p.diagnostics }

// Fetch drains Stream into memory. It exists so the provider satisfies
// Provider; real imports use Stream, which keeps memory bounded.
func (p *PBFProvider) Fetch(ctx context.Context, city domain.City) ([]domain.Candidate, error) {
	var candidates []domain.Candidate
	err := p.Stream(ctx, city, func(candidate domain.Candidate) error {
		candidates = append(candidates, candidate)
		return nil
	})
	return candidates, err
}

// Stream reads the file and calls yield for every mapped candidate until the
// file ends, yield fails or ctx is canceled. Nodes are mapped in batches so
// the Wikipedia enrichment works on a bounded number of elements at a time.
//
//nolint:gocyclo // one readable pass over the file
func (p *PBFProvider) Stream(ctx context.Context, city domain.City, yield func(domain.Candidate) error) error {
	if p.Open == nil {
		return ErrPBFNoOpener
	}
	file, err := p.Open()
	if err != nil {
		return fmt.Errorf("open osm pbf: %w", err)
	}
	defer file.Close() //nolint:errcheck // read-only handle: a close error is not actionable

	reader := NewPBFReader(file)
	p.fetched = 0
	issues := make(map[string]int)
	batchSize := p.enrichBatchSize()
	batch := make([]overpassElement, 0, batchSize)

	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		if p.Wikipedia != nil {
			if enrichErr := p.Wikipedia.Enrich(ctx, batch); enrichErr != nil {
				return fmt.Errorf("wikipedia enrichment: %w", enrichErr)
			}
		}
		now := p.currentTime()
		for _, element := range batch {
			candidate, reason, ok := candidateFor(element, city.Name, now, p.Mapper)
			if !ok {
				issues[reason]++
				if reason == dropReasonNoCategory {
					countUnknownTags(issues, element.Tags)
				}
				continue
			}
			if yieldErr := yield(candidate); yieldErr != nil {
				return yieldErr
			}
		}
		batch = batch[:0]
		return nil
	}

	err = reader.Each(ctx, func(node PBFNode) error {
		p.fetched++
		if p.Filter != nil && !p.Filter.Contains(node.Lat, node.Lon) {
			issues[dropReasonOutsideBBox]++
			return nil
		}
		element := overpassElement{Type: "node", ID: node.ID, Lat: node.Lat, Lon: node.Lon, Tags: node.Tags}
		if !node.Timestamp.IsZero() {
			element.Timestamp = node.Timestamp.Format(time.RFC3339)
		}
		batch = append(batch, element)
		if len(batch) < batchSize {
			return nil
		}
		return flush()
	})
	if err != nil {
		return err
	}
	if err := flush(); err != nil {
		return err
	}

	if reader.Ways > 0 {
		issues[dropReasonSkippedWays] = int(reader.Ways)
	}
	if reader.Relations > 0 {
		issues[dropReasonSkippedRelations] = int(reader.Relations)
	}
	p.diagnostics = sortedDiagnostics(issues)
	return nil
}

// enrichBatchSize returns the configured Wikipedia batch size or the default.
func (p *PBFProvider) enrichBatchSize() int {
	if p.EnrichBatch > 0 {
		return p.EnrichBatch
	}
	return defaultPBFEnrichBatch
}

// currentTime returns the configured clock or time.Now.
func (p *PBFProvider) currentTime() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}
