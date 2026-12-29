// Package places_atp_provider reads All The Places GeoJSON output
// (https://alltheplaces.xyz) and maps it onto the TripMate domain. All The
// Places collects places and their opening hours from companies' own websites
// and publishes the data under CC0.
package places_atp_provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
	places_osm_provider "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/provider/osm"
)

// ProviderName identifies All The Places in place_sources.
const ProviderName = "alltheplaces"

// defaultSourceURL is stored as the source URL when a feature has no usable
// @source_uri.
const defaultSourceURL = "https://alltheplaces.xyz"

// Drop reasons that only apply to the GeoJSON file; the mapping reasons come
// from the OSM mapper.
const (
	dropReasonMissingID          = "missing upstream id"
	dropReasonMissingCoordinates = "missing coordinates"
	dropReasonOutsideBBox        = "outside bbox"
)

// ErrNoOpener is returned when the provider has no file opener.
var ErrNoOpener = errors.New("alltheplaces provider has no file opener")

// feature is one All The Places GeoJSON feature.
type feature struct {
	Properties map[string]any `json:"properties"`
	Geometry   *geometry      `json:"geometry"`
	ID         string         `json:"id"`
}

// geometry is the GeoJSON geometry of a feature. Only Point is meaningful for
// a place.
type geometry struct {
	Type        string    `json:"type"`
	Coordinates []float64 `json:"coordinates"`
}

// featureCollection is the envelope of an All The Places GeoJSON file.
type featureCollection struct {
	Features []feature `json:"features"`
}

// Provider reads All The Places GeoJSON features from a local file.
type Provider struct {
	// Open returns the GeoJSON input. It is called once per Fetch.
	Open func() (io.ReadCloser, error)
	// Filter, when set, drops features outside the box.
	Filter *domain.BBox
	// Mapper selects the output language, currency and phone country code.
	Mapper places_osm_provider.Mapper
	// Now supplies the clock for source timestamps. Nil uses time.Now.
	Now func() time.Time
	// diagnostics explains the features the last Fetch dropped.
	diagnostics []domain.Diagnostic
	// fetched is the raw feature count of the last Fetch.
	fetched int
}

// Name returns the stable provider name stored in place_sources.
func (p *Provider) Name() string { return ProviderName }

// Fetched returns the raw feature count of the last Fetch.
func (p *Provider) Fetched() int { return p.fetched }

// Seen always returns nil: one All The Places file is a partial catalog (one
// spider, not a whole city), so an unseen place is no proof that it
// disappeared. A bulk import therefore never deactivates places.
func (p *Provider) Seen() []domain.SourceID { return nil }

// Diagnostics explains the features the last Fetch dropped, most frequent
// first.
func (p *Provider) Diagnostics() []domain.Diagnostic { return p.diagnostics }

// Fetch reads the GeoJSON file and maps every feature that has coordinates, a
// stable id and a TripMate category. It reports how many features were dropped
// and why.
func (p *Provider) Fetch(ctx context.Context, city domain.City) ([]domain.Candidate, error) {
	if p.Open == nil {
		return nil, ErrNoOpener
	}
	file, err := p.Open()
	if err != nil {
		return nil, fmt.Errorf("open alltheplaces geojson: %w", err)
	}
	defer file.Close() //nolint:errcheck // read-only handle: a close error is not actionable

	var collection featureCollection
	if err := json.NewDecoder(file).Decode(&collection); err != nil {
		return nil, fmt.Errorf("decode alltheplaces geojson: %w", err)
	}

	p.fetched = len(collection.Features)
	now := p.currentTime()
	candidates := make([]domain.Candidate, 0, len(collection.Features))
	issues := make(map[string]int)
	for _, feature := range collection.Features {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		candidate, reason, ok := p.mapFeature(feature, city.Name, now)
		if !ok {
			issues[reason]++
			continue
		}
		candidates = append(candidates, candidate)
	}
	p.diagnostics = sortedDiagnostics(issues)
	return candidates, nil
}

// mapFeature converts one GeoJSON feature into a candidate carrying the
// All The Places identity, or returns the drop reason.
func (p *Provider) mapFeature(feature feature, city string, now time.Time) (domain.Candidate, string, bool) {
	latitude, longitude, ok := feature.coordinates()
	if !ok {
		return domain.Candidate{}, dropReasonMissingCoordinates, false
	}
	if p.Filter != nil && !p.Filter.Contains(latitude, longitude) {
		return domain.Candidate{}, dropReasonOutsideBBox, false
	}
	externalID, ok := sourceID(feature.ID)
	if !ok {
		return domain.Candidate{}, dropReasonMissingID, false
	}
	tags := feature.tags()
	featureURL := featureSourceURL(tags)
	place, reason, ok := p.Mapper.MapTags(tags, latitude, longitude, featureURL, city, now)
	if !ok {
		return domain.Candidate{}, reason, false
	}
	return domain.Candidate{
		Source: domain.PlaceSource{
			Provider:        ProviderName,
			ExternalType:    "feature",
			ExternalID:      externalID,
			SourceURL:       featureURL,
			SourceUpdatedAt: now.UTC(),
		},
		Place: place,
	}, "", true
}

// coordinates returns the point coordinates of the feature.
func (f feature) coordinates() (float64, float64, bool) {
	if f.Geometry == nil || f.Geometry.Type != "Point" || len(f.Geometry.Coordinates) < 2 {
		return 0, 0, false
	}
	longitude, latitude := f.Geometry.Coordinates[0], f.Geometry.Coordinates[1]
	if latitude == 0 && longitude == 0 {
		return 0, 0, false
	}
	return latitude, longitude, true
}

// tags converts the GeoJSON properties into OSM-style tags: only scalar
// values are kept, and the All The Places street address fields fill the OSM
// street tag the mapper reads.
func (f feature) tags() map[string]string {
	tags := make(map[string]string, len(f.Properties))
	for key, value := range f.Properties {
		switch typed := value.(type) {
		case string:
			if trimmed := strings.TrimSpace(typed); trimmed != "" {
				tags[key] = trimmed
			}
		case float64:
			tags[key] = strconv.FormatFloat(typed, 'f', -1, 64)
		case bool:
			if typed {
				tags[key] = "yes"
			}
		}
	}
	if tags["addr:street"] == "" {
		for _, key := range []string{"@addr:street_address", "addr:street_address", "addr:full"} {
			if street := strings.Trim(strings.TrimSpace(tags[key]), ", "); street != "" {
				tags["addr:street"] = street
				break
			}
		}
	}
	return tags
}

// featureSourceURL returns the first usable http(s) URL of the feature, or
// the project website.
func featureSourceURL(tags map[string]string) string {
	for _, key := range []string{"@source_uri", "website"} {
		if value := tags[key]; value != "" && domain.ValidateURL(value) == nil {
			return value
		}
	}
	return defaultSourceURL
}

// sourceID turns the string feature id into the positive BIGINT identity
// stored in place_sources.external_id. The hash is stable between runs.
func sourceID(featureID string) (int64, bool) {
	featureID = strings.TrimSpace(featureID)
	if featureID == "" {
		return 0, false
	}
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(featureID))
	value := int64(hash.Sum64() & math.MaxInt64)
	if value == 0 {
		value = 1
	}
	return value, true
}

// currentTime returns the configured clock or time.Now.
func (p *Provider) currentTime() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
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
