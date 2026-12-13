package domain

import (
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

// RouteStop is a single place visited during a route day, with its schedule
// and details.
type RouteStop struct {
	ArrivalTime   time.Time `json:"arrival_time"          example:"2026-10-28T12:00:00Z"`
	DepartureTime time.Time `json:"departure_time"        example:"2026-10-28T14:00:00Z"`

	Name        string     `json:"name"            example:"Name"`
	Description string     `json:"description"     example:"Description"`
	Categories  []Category `json:"categories"`
	Interests   []Interest `json:"interests"       example:"[history]"`
	Address     string     `json:"address"         example:"Russia, Nizhny Novgorod, Upper Volga Embankment, 7"`
	WebsiteURL  *string    `json:"website_url"`
	Phone       *string    `json:"phone"`

	OpeningHoursStatus OpeningHoursStatus `json:"opening_hours_status"      example:"unrestricted"`

	WorkingHours []WorkingHours `json:"working_hours"`

	Coordinates Coordinates `json:"coordinates"`

	ID      int64 `json:"id"           example:"1"`
	PlaceID int64 `json:"place_id"     example:"1"`

	Position int `json:"position"         example:"1"`

	VisitDurationMinutes int `json:"visit_duration_minutes"   example:"60"`
}

// Validate checks the stop's identity, details, coordinates, and schedule. It
// returns ErrNilRouteStop for a nil receiver; all sentinel errors match with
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
	if err := validateID(s.ID); err != nil {
		return err
	}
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

	return validateRouteStopTimesOrder(s.ArrivalTime, s.VisitDurationMinutes, s.DepartureTime)
}
