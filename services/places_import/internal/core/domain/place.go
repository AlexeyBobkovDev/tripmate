// Package domain holds the TripMate place model shared by the importer:
// places, coordinates, opening hours, ticket prices and their validation
// against the route_generator schema. It is the innermost layer of the
// pipeline: providers map upstream data onto it, and the service and the
// repository consume it without knowing any provider.
package domain

import (
	"math"
	"regexp"
	"strings"
	"unicode/utf8"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

// phonePattern matches the E.164-ish numbers accepted by the places_phone
// constraint.
var phonePattern = regexp.MustCompile(`^\+[0-9]{10,15}$`)

// maxNameLength is the length of the places.name VARCHAR column.
const maxNameLength = 255

// Place is one imported point of interest with everything the
// route_generator schema stores for it. Coordinates are WGS84 degrees and
// VisitDurationMinutes is a positive number of minutes.
type Place struct {
	WebsiteURL           *string
	Phone                *string
	Status               PlaceStatus
	Description          string
	Address              string
	PlaceType            PlaceType
	Name                 string
	OpeningHoursStatus   OpeningHoursStatus
	Categories           []Category
	Interests            []Interest
	OpeningHours         []OpeningHours
	Exceptions           []OpeningHourException
	RecurringExceptions  []RecurringException
	TicketPrices         []TicketPrice
	Longitude            float64
	VisitDurationMinutes int
	Latitude             float64
}

// Coordinates returns the WGS84 point of the place.
func (p Place) Coordinates() Coordinates {
	return Coordinates{Latitude: p.Latitude, Longitude: p.Longitude}
}

// Validate checks every field against the route_generator schema constraints:
// it mirrors the places CHECKs, the weekly opening hours, the exceptions and
// the ticket prices. All failures are joined.
func (p Place) Validate() error {
	err := error(nil)
	if name := strings.TrimSpace(p.Name); name == "" || utf8.RuneCountInString(name) > maxNameLength {
		err = joinError(core_errors.ErrInvalidPlaceName, err)
	}
	if strings.TrimSpace(p.Description) == "" {
		err = joinError(core_errors.ErrInvalidDescription, err)
	}
	if strings.TrimSpace(p.Address) == "" {
		err = joinError(core_errors.ErrInvalidAddress, err)
	}
	err = joinError(validatePlaceType(p.PlaceType), err)
	err = joinError(validateCategories(p.Categories), err)
	err = joinError(validateInterests(p.Interests), err)
	err = joinError(p.Coordinates().Validate(), err)
	err = joinError(validateOptionalWebsite(p.WebsiteURL), err)
	err = joinError(validateOptionalPhone(p.Phone), err)
	if p.VisitDurationMinutes <= 0 || p.VisitDurationMinutes > math.MaxInt16 {
		err = joinError(core_errors.ErrInvalidVisitDuration, err)
	}
	err = joinError(validatePlaceStatus(p.Status), err)
	err = joinError(validateOpeningHoursStatus(p.OpeningHoursStatus), err)
	for _, hours := range p.OpeningHours {
		err = joinError(hours.Validate(), err)
	}
	for _, exception := range p.Exceptions {
		err = joinError(exception.Validate(), err)
	}
	for _, exception := range p.RecurringExceptions {
		err = joinError(exception.Validate(), err)
	}
	for _, price := range p.TicketPrices {
		err = joinError(price.Validate(), err)
	}
	return err
}

// validateOptionalWebsite checks the places_website_url constraint.
func validateOptionalWebsite(website *string) error {
	if website == nil {
		return nil
	}
	return ValidateURL(*website)
}

// validateOptionalPhone checks the places_phone constraint.
func validateOptionalPhone(phone *string) error {
	if phone == nil {
		return nil
	}
	if len(*phone) > 32 || !phonePattern.MatchString(*phone) {
		return core_errors.ErrInvalidPhoneNumber
	}
	return nil
}

// Candidate is one place fetched from a provider together with the upstream
// source identity it came from.
type Candidate struct {
	Source PlaceSource
	Place  Place
}
