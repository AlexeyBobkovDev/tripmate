package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

type Route struct {
	Status RouteStatus

	CreatedAt time.Time
	UpdatedAt time.Time

	Days []RouteDay

	ID     int64
	TripID int64

	TripVersion int64
	Version     int64
}

func (r *Route) Validate() error {
	if r == nil {
		return core_errors.ErrNilRoute
	}
	if err := validateID(r.ID); err != nil {
		return err
	}
	if err := validateID(r.TripID); err != nil {
		return err
	}
	if err := validateVersion(r.TripVersion); err != nil {
		return err
	}
	if err := validateVersion(r.Version); err != nil {
		return err
	}
	if err := validateRouteStatus(r.Status); err != nil {
		return err
	}
	if err := validateRouteDays(r.Days); err != nil {
		return err
	}

	if err := validateCreatedAt(r.CreatedAt); err != nil {
		return err
	}
	if err := validateUpdatedAt(r.UpdatedAt); err != nil {
		return err
	}
	if err := validateSystemDatesOrder(r.CreatedAt, r.UpdatedAt, nil); err != nil {
		return err
	}

	return nil
}
