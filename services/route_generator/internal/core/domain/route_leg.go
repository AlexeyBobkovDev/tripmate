package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

// RouteLeg is a travel segment between two stops.
type RouteLeg struct {
	TravelMode TravelMode

	ID int64

	FromStopID int64
	ToStopID   int64

	Distance int
	Duration time.Duration
}

// Validate checks that the leg is non-nil, has positive IDs, a supported travel
// mode, and positive distance and duration. It returns ErrNilRouteLeg or the
// corresponding field error; all match with errors.Is.
func (l *RouteLeg) Validate() error {
	if l == nil {
		return core_errors.ErrNilRouteLeg
	}
	if err := validateID(l.ID); err != nil {
		return err
	}
	if err := validateID(l.FromStopID); err != nil {
		return err
	}
	if err := validateID(l.ToStopID); err != nil {
		return err
	}
	if l.FromStopID == l.ToStopID {
		return core_errors.ErrInvalidRouteLegStopReference
	}
	if err := validateRouteTravelMode(l.TravelMode); err != nil {
		return err
	}
	if err := validateRouteDistance(l.Distance); err != nil {
		return err
	}
	if err := validateRouteDuration(l.Duration); err != nil {
		return err
	}

	return nil
}
