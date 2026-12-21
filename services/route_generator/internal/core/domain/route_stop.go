package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

// RouteStop is a scheduled visit to a place within a route day.
type RouteStop struct {
	Name        string
	Description string
	Categories  []Category
	Interests   []Interest
	Address     string
	WebsiteURL  *string
	Phone       *string

	OpeningHoursStatus OpeningHoursStatus

	// ArrivalTime and DepartureTime bracket the visit: the departure must be
	// at least VisitDurationMinutes after the arrival.
	ArrivalTime   time.Time
	DepartureTime time.Time

	WorkingHours []WorkingHours

	PlaceID int64

	// Position is the 1-based order of the stop within its day.
	Position             int
	VisitDurationMinutes int
	Coordinates          Coordinates
}

// Validate checks the stop's identity (place ID and position), details (name,
// description, categories, interests, address, optional website and phone) and
// schedule (visit duration, working hours, coordinates, arrival and departure
// times). It returns ErrNilRouteStop or the first field error; all match with
// errors.Is.
func (s *RouteStop) Validate() error {
	if s == nil {
		return core_errors.ErrNilRouteStop
	}
	if err := s.validateIdentity(); err != nil {
		return err
	}
	if err := s.validateDetails(); err != nil {
		return err
	}

	return s.validateSchedule()
}

func (s *RouteStop) validateIdentity() error {
	if err := validateID(s.PlaceID); err != nil {
		return err
	}

	return validateRouteStopPosition(s.Position)
}

func (s *RouteStop) validateDetails() error {
	if err := validateRouteStopName(s.Name); err != nil {
		return err
	}
	if err := validateRouteStopDescription(s.Description); err != nil {
		return err
	}
	if err := validateCategories(s.Categories); err != nil {
		return err
	}
	if err := validateInterests(s.Interests); err != nil {
		return err
	}
	if err := validateRouteStopAddress(s.Address); err != nil {
		return err
	}
	if s.WebsiteURL != nil {
		if err := validateRouteStopWebsiteURL(*s.WebsiteURL); err != nil {
			return err
		}
	}
	if s.Phone != nil {
		if err := validatePhoneNumber(*s.Phone); err != nil {
			return err
		}
	}

	return nil
}

func (s *RouteStop) validateSchedule() error {
	if err := validateRouteStopVisitDurationMinutes(s.VisitDurationMinutes); err != nil {
		return err
	}
	if err := validateRouteStopWorkingHours(s.WorkingHours); err != nil {
		return err
	}
	if err := s.Coordinates.Validate(); err != nil {
		return err
	}
	if err := validateArrivalTime(s.ArrivalTime); err != nil {
		return err
	}
	if err := validateDepartureTime(s.DepartureTime); err != nil {
		return err
	}
	if err := validateOpeningHoursStatus(s.OpeningHoursStatus); err != nil {
		return err
	}

	return validateRouteStopTimesOrder(s.ArrivalTime, s.VisitDurationMinutes, s.DepartureTime)
}
