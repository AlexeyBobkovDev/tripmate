package domain

import core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"

// RouteCreate is a route ready to be persisted.
type RouteCreate struct {
	Status RouteStatus
	Days   []RouteDay
}

// Validate checks that the route is non-nil, has a supported status and at least
// one valid day. It returns ErrNilRouteCreate or a route/day validation error;
// all match with errors.Is.
func (r *RouteCreate) Validate() error {
	if r == nil {
		return core_errors.ErrNilRouteCreate
	}
	if err := validateRouteStatus(r.Status); err != nil {
		return err
	}
	if err := validateRouteDays(r.Days); err != nil {
		return err
	}

	return nil
}
