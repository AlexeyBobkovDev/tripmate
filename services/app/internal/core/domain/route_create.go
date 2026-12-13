package domain

import (
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// RouteCreate is the input for persisting a new route.
type RouteCreate struct {
	Status RouteStatus
	Days   []RouteDay
}

// Validate checks that the route has a supported status and at least one valid
// day. It returns ErrNilRouteCreate for a nil receiver; all sentinel errors
// match with errors.Is.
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
