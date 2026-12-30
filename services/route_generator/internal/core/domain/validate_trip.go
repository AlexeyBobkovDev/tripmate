package domain

import (
	"strings"
	"time"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

// timeNow returns the current UTC time; tests override it to make past/future
// checks deterministic.
var timeNow = func() time.Time { return time.Now().UTC() }

// isDateBeforeToday reports whether a calendar date is earlier than today in
// the date's own location. Trip dates are DATE values (midnight), so they must
// be compared by calendar day, not as instants against timeNow.
func isDateBeforeToday(date time.Time) bool {
	now := timeNow().In(date.Location())
	midnight := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, date.Location())
	return midnight.Before(today)
}

func validateTripStartDate(startDate time.Time) error {
	if startDate.IsZero() {
		return core_errors.ErrInvalidTripStartDate
	}
	if isDateBeforeToday(startDate) {
		return core_errors.ErrInvalidTripStartDate
	}
	return nil
}

func validateTripEndDate(endDate time.Time) error {
	if endDate.IsZero() {
		return core_errors.ErrInvalidTripEndDate
	}
	if isDateBeforeToday(endDate) {
		return core_errors.ErrInvalidTripEndDate
	}
	return nil
}

// validateTripDatesOrder requires the start and end dates to be equal because
// the planner currently handles single-day trips.
func validateTripDatesOrder(
	startDate,
	endDate time.Time,
) error {
	if !startDate.Equal(endDate) {
		return core_errors.ErrInvalidTripEndDate
	}
	return nil
}

func validateBudget(budget Money) error {
	return budget.Validate()
}

func validateTripName(name string) error {
	if len([]rune(strings.TrimSpace(name))) == 0 {
		return core_errors.ErrInvalidTripName
	}
	return nil
}

func validatePlanningArea(planningArea string) error {
	if len([]rune(strings.TrimSpace(planningArea))) == 0 {
		return core_errors.ErrInvalidPlanningArea
	}
	return nil
}

func validateCoordinates(coordinates Coordinates) error {
	return coordinates.Validate()
}

func validateInterests(interests []Interest) error {
	if len(interests) == 0 {
		return core_errors.ErrInvalidInterest
	}
	for _, interest := range interests {
		if len([]rune(strings.TrimSpace(string(interest)))) == 0 {
			return core_errors.ErrInvalidInterest
		}
		if _, ok := AllowedInterests[interest]; !ok {
			return core_errors.ErrUnsupportedInterest
		}
	}
	return nil
}

// validateTimeZone requires a non-empty, loadable time zone and accepts only
// Europe/Moscow.
func validateTimeZone(timeZone string) error {
	if len([]rune(strings.TrimSpace(timeZone))) == 0 {
		return core_errors.ErrInvalidTimeZone
	}
	if _, err := time.LoadLocation(timeZone); err != nil {
		return core_errors.ErrUnsupportedTimezone
	}
	if timeZone != "Europe/Moscow" {
		return core_errors.ErrUnsupportedTimezone
	}
	return nil
}

func validateTripStartTime(startTime time.Time) error {
	if startTime.IsZero() {
		return core_errors.ErrInvalidTripStartTime
	}
	if startTime.Before(timeNow()) {
		return core_errors.ErrInvalidTripStartTime
	}
	return nil
}

func validateTripEndTime(endTime time.Time) error {
	if endTime.IsZero() {
		return core_errors.ErrInvalidTripEndTime
	}
	if endTime.Before(timeNow()) {
		return core_errors.ErrInvalidTripEndTime
	}
	return nil
}
