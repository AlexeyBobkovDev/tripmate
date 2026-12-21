package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// Route is a generated travel plan for a trip, made of one or more days.
type Route struct {
	Status RouteStatus

	CreatedAt time.Time
	UpdatedAt time.Time

	Days []RouteDay

	ID     int64
	TripID int64

	// TripVersion is the version of the trip this route was generated from.
	TripVersion int64
	// Version is the route's own optimistic-lock version.
	Version int64
}

// Validate checks identity, versions, status, days, and timestamps. It returns
// ErrNilRoute for a nil receiver; all sentinel errors match with errors.Is.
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
