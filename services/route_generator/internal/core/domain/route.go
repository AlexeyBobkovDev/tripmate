package domain

import core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"

type Route struct {
	Status RouteStatus
	Days   []RouteDay
}

func (r *Route) Validate() error {
	if r == nil {
		return core_errors.ErrNilRoute
	}
	if err := validateRouteStatus(r.Status); err != nil {
		return err
	}
	if err := validateRouteDays(r.Days); err != nil {
		return err
	}

	return nil
}
