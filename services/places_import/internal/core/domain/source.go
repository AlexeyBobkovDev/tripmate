package domain

import (
	"strings"
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

// PlaceSource is the upstream identity of one imported record, stored in
// route_generator.place_sources. The triple (Provider, ExternalType,
// ExternalID) is unique.
type PlaceSource struct {
	// SourceUpdatedAt is the upstream last-edit time.
	SourceUpdatedAt time.Time
	// Provider names the upstream, such as "osm".
	Provider string
	// ExternalType and ExternalID identify the record upstream.
	ExternalType string
	SourceURL    string
	ExternalID   int64
}

// Validate mirrors the place_sources constraints.
func (s PlaceSource) Validate() error {
	err := error(nil)
	if strings.TrimSpace(s.Provider) == "" {
		err = joinError(core_errors.ErrInvalidProvider, err)
	}
	if strings.TrimSpace(s.ExternalType) == "" {
		err = joinError(core_errors.ErrInvalidExternalType, err)
	}
	if s.ExternalID <= 0 {
		err = joinError(core_errors.ErrInvalidExternalID, err)
	}
	if validateErr := ValidateURL(s.SourceURL); validateErr != nil {
		err = joinError(core_errors.ErrInvalidSourceURL, err)
	}
	if s.SourceUpdatedAt.IsZero() {
		err = joinError(core_errors.ErrInvalidSourceUpdatedAt, err)
	}
	return err
}

// SourceID identifies one upstream record: the type and id stored in
// place_sources.
type SourceID struct {
	// Type is the upstream element type, such as "node".
	Type string
	// ID is the upstream element id.
	ID int64
}
