package domain

import "time"

type RouteStop struct {
	PlaceID int

	Position int

	Name                 string
	Description          string
	Categories           []Category
	Interests            []Interest
	Address              string
	WebsiteURL           *string
	Phone                *string
	VisitDurationMinutes int

	OpeningHoursStatus OpeningHoursStatus

	WorkingHours []WorkingHours

	Coordinates Coordinates

	ArrivalTime   time.Time
	DepartureTime time.Time
}

func (s *RouteStop) Validate() error {
	if err := validateID(s.PlaceID); err != nil {
		return err
	}
	if err := validateRouteStopPosition(s.Position); err != nil {
		return err
	}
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
	if err := validateRouteStopTimesOrder(s.ArrivalTime, s.VisitDurationMinutes, s.DepartureTime); err != nil {
		return err
	}

	return nil
}
