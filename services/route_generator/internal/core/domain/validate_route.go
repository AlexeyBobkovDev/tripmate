package domain

import (
	"net/url"
	"strings"
	"time"

	"github.com/nyaruka/phonenumbers"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

func validateRouteTravelMode(travelMode TravelMode) error {
	switch travelMode {
	case TravelModeWalking,
		TravelModeCycling,
		TravelModeDriving,
		TravelModeTransit:
		return nil
	default:
		return core_errors.ErrUnsupportedRouteTravelMode
	}
}

func validateCategories(categories []Category) error {
	for _, category := range categories {
		if len([]rune(strings.TrimSpace(string(category)))) == 0 {
			return core_errors.ErrInvalidCategory
		}
		if _, ok := AllowedCategories[category]; !ok {
			return core_errors.ErrUnsupportedCategory
		}
	}
	return nil
}

func validateRouteDistance(distance int) error {
	if distance <= 0 {
		return core_errors.ErrInvalidRouteDistance
	}
	return nil
}

func validateRouteDuration(duration time.Duration) error {
	if duration <= 0 {
		return core_errors.ErrInvalidRouteDuration
	}
	return nil
}

func validateRouteStatus(tripStatus RouteStatus) error {
	switch tripStatus {
	case RouteStatusGenerated,
		RouteStatusEdited:
		return nil
	default:
		return core_errors.ErrUnsupportedRouteStatus
	}
}

func validateRouteDays(days []RouteDay) error {
	if len(days) == 0 {
		return core_errors.ErrInvalidRouteDaysAmount
	}
	for _, day := range days {
		if err := day.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func validateRouteStopPosition(position int) error {
	if position <= 0 {
		return core_errors.ErrInvalidRouteStopPosition
	}
	return nil
}

func validateRouteStopName(name string) error {
	if len([]rune(name)) == 0 {
		return core_errors.ErrInvalidRouteStopName
	}
	return nil
}

func validateRouteStopDescription(description string) error {
	if len([]rune(description)) == 0 {
		return core_errors.ErrInvalidRouteStopDescription
	}
	return nil
}

func validateArrivalTime(arrivalTime time.Time) error {
	if arrivalTime.IsZero() {
		return core_errors.ErrInvalidRouteArrivalTime
	}
	return nil
}

func validateDepartureTime(departureTime time.Time) error {
	if departureTime.IsZero() {
		return core_errors.ErrInvalidRouteDepartureTime
	}
	return nil
}

// validateRouteStopTimesOrder requires the departure not to precede the arrival
// and the visit duration to fit inside that interval.
func validateRouteStopTimesOrder(arrivalTime time.Time, visitDurationMinutes int, departureTime time.Time) error {
	if visitDurationMinutes < 0 {
		return core_errors.ErrInvalidRouteStopDatesOrder
	}
	if arrivalTime.After(departureTime) {
		return core_errors.ErrInvalidRouteStopDatesOrder
	}
	if arrivalTime.Add(time.Duration(visitDurationMinutes) * time.Minute).After(departureTime) {
		return core_errors.ErrInvalidRouteStopDatesOrder
	}
	return nil
}

// validateRouteDayDate rejects zero dates and dates before today in the date's
// own location.
func validateRouteDayDate(date time.Time) error {
	if date.IsZero() {
		return core_errors.ErrInvalidRouteDayDate
	}
	now := time.Now().In(date.Location())

	dateMidnight := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, date.Location())

	if dateMidnight.Before(today) {
		return core_errors.ErrInvalidRouteDayDate
	}
	return nil
}

func validateRouteDayDayNumber(dayNumber int) error {
	if dayNumber <= 0 {
		return core_errors.ErrInvalidRouteDayDayNumber
	}
	return nil
}

// validateStopsAndLegs checks that stop positions are unique and that every leg
// references two distinct existing stops. It is currently unused.
func validateStopsAndLegs(stops []RouteStop, legs []RouteLeg) error {
	existingStops := map[int64]struct{}{}

	for _, stop := range stops {
		if _, ok := existingStops[int64(stop.Position)]; ok {
			return core_errors.ErrDuplicateRouteStopID
		}
		existingStops[int64(stop.Position)] = struct{}{}
	}

	for _, leg := range legs {
		if leg.FromStopID == leg.ToStopID {
			return core_errors.ErrInvalidRouteLegStopReference
		}
		if _, ok := existingStops[leg.FromStopID]; !ok {
			return core_errors.ErrInvalidRouteLegStopReference
		}
		if _, ok := existingStops[leg.ToStopID]; !ok {
			return core_errors.ErrInvalidRouteLegStopReference
		}
	}
	return nil
}

func validateRouteStopAddress(address string) error {
	if len([]rune(address)) == 0 {
		return core_errors.ErrInvalidAddress
	}
	return nil
}

func validateRouteStopWebsiteURL(websiteURL string) error {
	if len([]rune(websiteURL)) == 0 {
		return core_errors.ErrInvalidWebsiteURL
	}
	parsed, err := url.Parse(websiteURL)
	if err != nil || !parsed.IsAbs() || parsed.Host == "" {
		return core_errors.ErrInvalidWebsiteURL
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return core_errors.ErrInvalidWebsiteURL
	}
	return nil
}

// validateRouteStopVisitDurationMinutes accepts 1 to 1440 minutes, i.e. at most
// a full day.
func validateRouteStopVisitDurationMinutes(visitDurationMinutes int) error {
	if visitDurationMinutes <= 0 || visitDurationMinutes > 1440 {
		return core_errors.ErrInvalidRouteStopVisitDurationMinutes
	}
	return nil
}

// validateRouteStopWorkingHours rejects an interval whose closing time is not
// after its opening time; intervals with an unknown bound are skipped.
func validateRouteStopWorkingHours(workingHours []WorkingHours) error {
	for _, openingHour := range workingHours {
		if openingHour.OpensAt != nil && openingHour.ClosesAt != nil {
			if *openingHour.OpensAt >= *openingHour.ClosesAt {
				return core_errors.ErrInvalidRouteStopOpeningHours
			}
		}
	}
	return nil
}

func validateOpeningHoursStatus(openingHoursStatus OpeningHoursStatus) error {
	switch openingHoursStatus {
	case OpeningHoursStatusKnown,
		OpeningHoursStatusUnrestricted,
		OpeningHoursStatusUnknown:
		return nil
	default:
		return core_errors.ErrUnsupportedOpeningHoursStatus
	}
}

// validatePhoneNumber accepts only numbers that parse, are valid, and are
// already written in canonical E.164 form.
func validatePhoneNumber(phoneNumber string) error {
	num, err := phonenumbers.Parse(phoneNumber, "")
	if err != nil {
		return core_errors.ErrInvalidPhoneNumber
	}

	if !phonenumbers.IsValidNumber(num) {
		return core_errors.ErrInvalidPhoneNumber
	}

	if phoneNumber != phonenumbers.Format(num, phonenumbers.E164) {
		return core_errors.ErrInvalidPhoneNumber
	}
	return nil
}
