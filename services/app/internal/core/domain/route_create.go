package domain

import (
	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

type RouteCreate struct {
	Status RouteStatus
	Days   []RouteDay
}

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
