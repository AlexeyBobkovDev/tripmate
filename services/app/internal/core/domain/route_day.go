package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// RouteDay is one day of a route with its ordered stops and legs.
type RouteDay struct {
	Date time.Time `json:"date"         example:"2026-10-28T12:00:00Z"`

	Stops []RouteStop
	Legs  []RouteLeg

	ID int64 `json:"id"    example:"1"`

	DayNumber int `json:"day_number"   example:"1"`
}

// Validate checks the day's identity, date, day number, and stops. It returns
// ErrNilRouteDay for a nil receiver, ErrInvalidRouteDayStopsAmount when there
// are no stops, and the errors of the first invalid stop; all sentinel errors
// match with errors.Is.
func (d *RouteDay) Validate() error {
	if d == nil {
		return core_errors.ErrNilRouteDay
	}
	if err := validateID(d.ID); err != nil {
		return err
	}
	if err := validateRouteDayDate(d.Date); err != nil {
		return err
	}
	if err := validateRouteDayDayNumber(d.DayNumber); err != nil {
		return err
	}
	if len(d.Stops) == 0 {
		return core_errors.ErrInvalidRouteDayStopsAmount
	}
	for _, stop := range d.Stops {
		if err := stop.Validate(); err != nil {
			return err
		}
	}

	// for _, leg := range d.Legs {
	// 	if err := leg.Validate(); err != nil {
	// 		return err
	// 	}
	// }

	// if err := validateStopsAndLegs(d.Stops, d.Legs); err != nil {
	// 	return err
	// }

	return nil
}
