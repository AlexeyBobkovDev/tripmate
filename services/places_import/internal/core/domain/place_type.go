package domain

import (
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

// PlaceType describes how a place is experienced. The values mirror the
// route_generator.place_type enum.
type PlaceType string

// Supported place types.
const (
	PlaceTypeExterior   PlaceType = "exterior"
	PlaceTypeInterior   PlaceType = "interior"
	PlaceTypeGuidedTour PlaceType = "guided_tour"
	PlaceTypeEvent      PlaceType = "event"
)

// AllowedPlaceTypes is the set of place types the database enum accepts.
var AllowedPlaceTypes = map[PlaceType]struct{}{
	PlaceTypeExterior:   {},
	PlaceTypeInterior:   {},
	PlaceTypeGuidedTour: {},
	PlaceTypeEvent:      {},
}

// validatePlaceType checks that the value is a supported place type.
func validatePlaceType(placeType PlaceType) error {
	if _, ok := AllowedPlaceTypes[placeType]; !ok {
		return core_errors.ErrInvalidPlaceType
	}
	return nil
}

// OpeningHoursStatus describes how much is known about a place's opening
// hours. The values mirror the route_generator.opening_hours_status enum.
type OpeningHoursStatus string

// Supported opening hours statuses.
const (
	OpeningHoursStatusKnown        OpeningHoursStatus = "known"
	OpeningHoursStatusUnrestricted OpeningHoursStatus = "unrestricted"
	OpeningHoursStatusUnknown      OpeningHoursStatus = "unknown"
)

// AllowedOpeningHoursStatuses is the set of statuses the database enum
// accepts.
var AllowedOpeningHoursStatuses = map[OpeningHoursStatus]struct{}{
	OpeningHoursStatusKnown:        {},
	OpeningHoursStatusUnrestricted: {},
	OpeningHoursStatusUnknown:      {},
}

// validateOpeningHoursStatus checks that the value is a supported status.
func validateOpeningHoursStatus(status OpeningHoursStatus) error {
	if _, ok := AllowedOpeningHoursStatuses[status]; !ok {
		return core_errors.ErrInvalidOpeningStatus
	}
	return nil
}

// PlaceStatus describes whether a place is usable by route generation. The
// values mirror the places_status constraint.
type PlaceStatus string

// Supported place statuses.
const (
	PlaceStatusActive            PlaceStatus = "active"
	PlaceStatusInactive          PlaceStatus = "inactive"
	PlaceStatusTemporarilyClosed PlaceStatus = "temporarily_closed"
)

// AllowedPlaceStatuses is the set of statuses the places_status constraint
// accepts.
var AllowedPlaceStatuses = map[PlaceStatus]struct{}{
	PlaceStatusActive:            {},
	PlaceStatusInactive:          {},
	PlaceStatusTemporarilyClosed: {},
}

// validatePlaceStatus checks that the value is a supported status.
func validatePlaceStatus(status PlaceStatus) error {
	if _, ok := AllowedPlaceStatuses[status]; !ok {
		return core_errors.ErrInvalidPlaceStatus
	}
	return nil
}
