package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// RouteLeg connects two consecutive stops of a route day.
type RouteLeg struct {
	TravelMode TravelMode `json:"travel_mode"                              example:"walking"`

	ID int64 `json:"id"    example:"1"`

	FromStopID int64 `json:"from_stop_id"   example:"1"`
	ToStopID   int64 `json:"to_stop_id"     example:"1"`

	Distance int           `json:"distance"                                 example:"100"`
	Duration time.Duration `json:"duration"      swaggertype:"integer"      example:"800"`
}

// Validate checks the leg's identity, travel mode, distance, and duration. It
// returns ErrNilRouteLeg for a nil receiver; all sentinel errors match with
// errors.Is.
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
