// Package osm fetches OpenStreetMap places through the Overpass API or a
// local OSM PBF extract and maps their tags onto the TripMate domain. It is
// one of the providers of the import pipeline: the service consumes its
// candidates and the repository stores them.
package places_osm_provider

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// ProviderName identifies OpenStreetMap in place_sources.
const ProviderName = "osm"

// Provider fetches OpenStreetMap places through Overpass.
type Provider struct {
	// Overpass is the client used to query OpenStreetMap data.
	Overpass *OverpassClient
	// Wikipedia fills missing descriptions and websites from the wikipedia
	// and wikidata tags. A nil value disables the enrichment.
	Wikipedia *WikiEnricher
	// Mapper selects the output language and default ticket currency. The
	// zero value keeps Russian names and RUB.
	Mapper Mapper
	// Now supplies the clock for elements without an upstream timestamp.
	// A nil value uses time.Now.
	Now func() time.Time
	// diagnostics explains the elements the last Fetch dropped.
	diagnostics []domain.Diagnostic
	// seen keeps the upstream identities of the last Fetch.
	seen []domain.SourceID
	// fetched is the raw upstream record count of the last Fetch call.
	fetched int
}

// NewProvider returns the OpenStreetMap provider.
func NewProvider(overpass *OverpassClient) *Provider {
	if overpass == nil {
		overpass = NewOverpassClient()
	}
	return &Provider{Overpass: overpass}
}

// Name returns the stable provider name stored in place_sources.
func (p *Provider) Name() string { return ProviderName }

// Fetched returns the raw upstream record count of the last Fetch call.
func (p *Provider) Fetched() int { return p.fetched }

// Seen returns the upstream identities of the last Fetch call, including
// elements that did not map onto a candidate. The importer uses it to
// deactivate places that disappeared upstream.
func (p *Provider) Seen() []domain.SourceID { return p.seen }

// Diagnostics explains the elements the last Fetch dropped, most frequent
// first: missing fields, closed places and unrecognized tag values.
func (p *Provider) Diagnostics() []domain.Diagnostic { return p.diagnostics }

// Fetch queries Overpass, maps OSM tags onto the TripMate domain and attaches
// the OSM identity to every candidate. A partial Overpass answer fails the
// fetch instead of returning a truncated candidate list.
func (p *Provider) Fetch(ctx context.Context, city domain.City) ([]domain.Candidate, error) {
	elements, err := p.Overpass.Fetch(ctx, BuildQuery(city.BBox))
	if err != nil {
		return nil, err
	}
	if p.Wikipedia != nil {
		if err := p.Wikipedia.Enrich(ctx, elements); err != nil {
			return nil, fmt.Errorf("wikipedia enrichment: %w", err)
		}
	}
	p.fetched = len(elements)

	now := p.currentTime()
	candidates := make([]domain.Candidate, 0, len(elements))
	seen := make([]domain.SourceID, 0, len(elements))
	issues := make(map[string]int)
	for _, element := range elements {
		seen = append(seen, domain.SourceID{Type: element.Type, ID: element.ID})
		candidate, reason, ok := candidateFor(element, city.Name, now, p.Mapper)
		if !ok {
			issues[reason]++
			if reason == dropReasonNoCategory {
				countUnknownTags(issues, element.Tags)
			}
			continue
		}
		candidates = append(candidates, candidate)
	}
	p.seen = seen
	p.diagnostics = sortedDiagnostics(issues)
	return candidates, nil
}

// candidateFor maps one element onto a candidate carrying its OSM identity,
// or returns the drop reason.
func candidateFor(element overpassElement, city string, now time.Time, mapper Mapper) (domain.Candidate, string, bool) {
	place, reason, ok := mapper.MapElement(element, city, now)
	if !ok {
		return domain.Candidate{}, reason, false
	}
	return domain.Candidate{
		Source: domain.PlaceSource{
			Provider:        ProviderName,
			ExternalType:    element.Type,
			ExternalID:      element.ID,
			SourceURL:       elementURL(element),
			SourceUpdatedAt: elementUpdatedAt(element.Timestamp, now),
		},
		Place: place,
	}, "", true
}

// unknownTagKeys are the upstream keys the mapper understands. A value that
// matches no rule is reported so the rule table can be extended deliberately.
//
//nolint:goconst // OSM tag names are data: they read better as literals
var unknownTagKeys = []string{"tourism", "leisure", "amenity", "historic"}

// countUnknownTags records the known-key values of an element that produced no
// category, so the report shows which upstream values are still unmapped.
func countUnknownTags(counters map[string]int, tags map[string]string) {
	for _, key := range unknownTagKeys {
		if value := tags[key]; value != "" {
			counters["unknown "+key+"="+value]++
		}
	}
}

// sortedDiagnostics converts the anomaly counters into a deterministic report
// list: most frequent first, ties broken by reason.
func sortedDiagnostics(counters map[string]int) []domain.Diagnostic {
	diagnostics := make([]domain.Diagnostic, 0, len(counters))
	for reason, count := range counters {
		diagnostics = append(diagnostics, domain.Diagnostic{Reason: reason, Count: count})
	}
	slices.SortFunc(diagnostics, func(left, right domain.Diagnostic) int {
		if left.Count != right.Count {
			return right.Count - left.Count
		}
		return strings.Compare(left.Reason, right.Reason)
	})
	return diagnostics
}

// currentTime returns the configured clock or time.Now.
func (p *Provider) currentTime() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

// elementURL returns the openstreetmap.org page of one element.
func elementURL(element overpassElement) string {
	return fmt.Sprintf("https://www.openstreetmap.org/%s/%d", element.Type, element.ID)
}

// BuildQuery renders the Overpass QL query for a bounding box. It requests
// named points of interest that fit the TripMate place model for nodes, ways
// and relations, and asks for center coordinates and metadata: the timestamp
// drives refresh decisions, so an unchanged upstream record is skipped.
func BuildQuery(bbox string) string {
	filters := []string{
		`["name"]["tourism"~"^(museum|attraction|gallery|viewpoint|zoo|aquarium|theme_park)$"]`,
		`["name"]["historic"]`,
		`["name"]["leisure"~"^(park|garden|stadium|water_park)$"]`,
		`["name"]["amenity"~"^(theatre|cinema|restaurant|cafe|bar|fast_food|marketplace|place_of_worship|nightclub|concert_hall|events_venue|exhibition_centre)$"]`, //nolint:misspell // OSM uses the British spelling for the amenity tag
	}

	parts := make([]string, 0, len(filters))
	for _, filter := range filters {
		parts = append(parts, fmt.Sprintf("nwr%s(%s);", filter, bbox))
	}

	return "[out:json][timeout:120];(\n" + strings.Join(parts, "\n") + "\n);out meta center;"
}
