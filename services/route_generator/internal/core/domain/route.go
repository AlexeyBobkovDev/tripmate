package domain

import core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"

// Route is a generated or edited multi-day itinerary.
type Route struct {
	Status RouteStatus
	Days   []RouteDay
}

// Validate checks that the route is non-nil, has a supported status and at least
// one valid day. It returns ErrNilRoute or a route/day validation error; all
// match with errors.Is.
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
