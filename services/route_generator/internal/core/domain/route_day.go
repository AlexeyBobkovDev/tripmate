package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

type RouteDay struct {
	Date time.Time

	Stops []RouteStop
	Legs  []RouteLeg

	ID        int64
	DayNumber int
}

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
