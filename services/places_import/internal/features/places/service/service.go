// Package places_service orchestrates one import run: a provider fetches and
// maps upstream places, the importer matches them against stored ones, and the
// repository writes the result into the route_generator storage. It defines
// the interfaces between those layers, so providers and storage stay
// interchangeable.
package places_service

import (
	"context"
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// PlaceRepository is the storage side of the import.
type PlaceRepository interface {
	// CityID returns the city id, creating the row when missing.
	CityID(ctx context.Context, name string) (int64, error)
	// FindSource returns the stored source for an upstream identity, or nil.
	FindSource(ctx context.Context, provider, externalType string, externalID int64) (*StoredSource, error)
	// MatchPlaceByName returns the nearest place with the same name (ignoring
	// case) within 150 meters in the city, or nil.
	MatchPlaceByName(ctx context.Context, cityID int64, name string, coordinates domain.Coordinates) (*PlaceMatch, error)
	// MatchPlaceByWebsite returns the place owning the website, or nil.
	MatchPlaceByWebsite(ctx context.Context, website string) (*PlaceMatch, error)
	// WebsiteAvailable reports whether no place except excludePlaceID uses
	// the website.
	WebsiteAvailable(ctx context.Context, website string, excludePlaceID int64) (bool, error)
	// InsertPlace stores a new place with all its detail rows and source.
	InsertPlace(ctx context.Context, cityID int64, source domain.PlaceSource, place domain.Place) error
	// UpdatePlace refreshes a stored place and its source from upstream data,
	// replacing all detail rows.
	UpdatePlace(ctx context.Context, stored StoredSource, source domain.PlaceSource, place domain.Place) error
	// EnrichPlace merges the provider-owned details of place into an existing
	// place and upserts its source row. Coordinates, name and the other
	// non-provider fields stay unchanged.
	EnrichPlace(ctx context.Context, placeID int64, source domain.PlaceSource, place domain.Place) error
	// LinkSource attaches a source to an existing place idempotently.
	LinkSource(ctx context.Context, placeID int64, source domain.PlaceSource) error
	// SetPlaceStatus updates the status of one place.
	SetPlaceStatus(ctx context.Context, placeID int64, status domain.PlaceStatus) error
	// DeactivateMissing marks the active places of the city that have a
	// source of the provider but no longer appear upstream as inactive and
	// returns how many rows changed.
	DeactivateMissing(ctx context.Context, cityID int64, provider string, seen []domain.SourceID) (int, error)
}

// StoredSource is a place_sources row together with the status of its place.
type StoredSource struct {
	// UpdatedAt is the upstream last-edit time of the source.
	UpdatedAt time.Time
	// Status is the current status of the owning place.
	Status domain.PlaceStatus
	// ID is the place_sources row id; PlaceID is the owning place.
	ID      int64
	PlaceID int64
}

// PlaceMatch is an existing place that a candidate was matched to.
type PlaceMatch struct {
	Name    string
	PlaceID int64
	// Latitude and Longitude are the stored coordinates: the importer uses
	// them to tell a real duplicate from a chain branch or a moved place.
	Latitude  float64
	Longitude float64
	// ByWebsite reports that the match came from the shared website.
	ByWebsite bool
}

// Provider is the upstream side of the import.
type Provider interface {
	// Fetch returns the mapped candidates of the city.
	Fetch(ctx context.Context, city domain.City) ([]domain.Candidate, error)
	// Seen returns the upstream identities of the last fetch, including
	// elements that did not map onto a candidate.
	Seen() []domain.SourceID
	// Fetched returns the raw upstream record count of the last fetch.
	Fetched() int
	// Name returns the provider name stored in place_sources.
	Name() string
}

// DiagnosticsProvider is the optional provider side of the report: it explains
// the records the last fetch dropped or could not map, most frequent first.
type DiagnosticsProvider interface {
	Diagnostics() []domain.Diagnostic
}

// StreamingProvider is the optional provider side of a bulk import: it yields
// mapped candidates incrementally instead of returning them all at once, so a
// country-sized extract never has to fit in memory.
type StreamingProvider interface {
	Provider
	// Stream calls yield for every mapped candidate until the input ends,
	// yield fails or ctx is canceled. Fetched and Diagnostics describe the
	// elements read when Stream returns.
	Stream(ctx context.Context, city domain.City, yield func(domain.Candidate) error) error
}

// BatchRepository is the optional storage side of a bulk import: it can group
// several repository calls into one database transaction.
type BatchRepository interface {
	PlaceRepository
	// InBatch runs fn with a repository bound to one transaction. The
	// transaction commits when fn returns nil and rolls back otherwise.
	InBatch(ctx context.Context, fn func(PlaceRepository) error) error
}
