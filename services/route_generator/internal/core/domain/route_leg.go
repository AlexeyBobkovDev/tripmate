package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

type RouteLeg struct {
	TravelMode TravelMode

	ID int64

	FromStopID int64
	ToStopID   int64

	Distance int
	Duration time.Duration
}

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
